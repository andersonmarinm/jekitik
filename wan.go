package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type wanChoice struct {
	Name, Label, Operator string
	DownMbps, UpMbps      float64
}
type wanSettings struct {
	Manual    bool
	Interval  int
	Retention int
	Links     []wanChoice
}
type wanLink struct {
	Name, Type, Parent, Evidence, Address string
	Running                               bool
	RX, TX, RXP, TXP                      uint64
	Valid                                 bool
	ID                                    string
}
type wanRate struct {
	Name             string
	At               int64
	Download, Upload float64
	RX, TX           uint64
	Seconds          float64
}
type wanBucket struct {
	Download, Upload float64
	Count            int
	Name             string
	At               int64
	RX, TX           uint64
	Seconds          float64
}
type wanReading struct {
	Link   wanLink
	At     time.Time
	Uptime int64
}
type wanCollector struct {
	mu             sync.Mutex
	db             *sql.DB
	settings       wanSettings
	router         *router
	source         string
	links          []wanLink
	selection      []string
	previous       map[string]wanReading
	rates          map[string]wanRate
	samples        []wanRate
	pending        map[string]wanBucket
	state, warning string
	at             time.Time
	discoveryAt    time.Time
	discovery      map[string]wanLink
	topologyOK     bool
	generation     uint64
}

func newWAN(db *sql.DB) *wanCollector {
	w := &wanCollector{db: db, settings: wanSettings{Interval: 5, Retention: 30}, state: "initial", previous: map[string]wanReading{}, rates: map[string]wanRate{}, pending: map[string]wanBucket{}}
	var raw string
	if db.QueryRow("SELECT document FROM wan_settings WHERE id=1").Scan(&raw) == nil {
		var c wanSettings
		if json.Unmarshal([]byte(raw), &c) == nil && validWANSettings(c) == nil {
			w.settings = c
		}
	}
	return w
}
func validWANSettings(c wanSettings) error {
	if c.Interval < 5 || c.Interval > 60 || c.Retention < 1 || c.Retention > 30 || len(c.Links) > 16 {
		return errors.New("intervalo 5–60 s, retenção 1–30 dias e até 16 WANs")
	}
	seen := map[string]bool{}
	for _, x := range c.Links {
		if x.Name == "" || len(x.Name) > 128 || len(x.Label) > 80 || len(x.Operator) > 80 || seen[x.Name] || x.DownMbps < 0 || x.UpMbps < 0 || x.DownMbps > 1000000 || x.UpMbps > 1000000 {
			return errors.New("WAN inválida ou duplicada")
		}
		seen[x.Name] = true
	}
	return nil
}
func rosTrue(s string) bool { return s == "true" || s == "yes" || s == "1" }
func parseWANRows(rows []map[string]string) map[string]wanLink {
	out := map[string]wanLink{}
	for _, r := range rows {
		n := r["name"]
		if n == "" || len(n) > 128 {
			continue
		}
		rx, e := strconv.ParseUint(r["rx-byte"], 10, 64)
		tx, f := strconv.ParseUint(r["tx-byte"], 10, 64)
		rp, g := strconv.ParseUint(r["rx-packet"], 10, 64)
		tp, h := strconv.ParseUint(r["tx-packet"], 10, 64)
		out[n] = wanLink{Name: n, ID: r[".id"], Type: r["type"], Running: rosTrue(r["running"]) && !rosTrue(r["disabled"]), RX: rx, TX: tx, RXP: rp, TXP: tp, Valid: e == nil && f == nil && g == nil && h == nil}
	}
	return out
}
func wanSource(r *router) string {
	if r == nil {
		return ""
	}
	s := r.endpoint
	switch t := r.transport.(type) {
	case *nativeTransport:
		s = t.address
	case *sshTransport:
		s = t.address
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(r.protocol+"\x00"+s)))
}

// A single selection never sums a parent with its child. Complex topology
// requires explicit selection of independent accounting boundaries.
func selectWAN(links map[string]wanLink, c wanSettings, topologyOK bool) ([]string, string) {
	names := []string{}
	if c.Manual {
		for _, l := range c.Links {
			if _, ok := links[l.Name]; !ok {
				return nil, "Interface selecionada ausente: " + l.Name
			}
			names = append(names, l.Name)
		}
	} else {
		for n, l := range links {
			if l.Evidence == "Lista WAN" {
				names = append(names, n)
			}
		}
		if len(names) > 16 {
			return nil, "Muitas WANs candidatas; confirme manualmente."
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return nil, "Nenhuma WAN selecionada; confirme as interfaces no Controle de banda."
	}
	if !topologyOK && len(names) > 1 {
		return nil, "Topologia incompleta; não é seguro agregar múltiplas WANs."
	}
	selected := map[string]bool{}
	for _, n := range names {
		selected[n] = true
	}
	for _, n := range names {
		l := links[n]
		if len(names) > 1 && (l.Type == "bridge" || l.Type == "bond" || l.Type == "bonding" || strings.Contains(l.Type, "tunnel") || strings.Contains(l.Type, "wireguard") || strings.Contains(l.Type, "gre") || strings.Contains(l.Type, "eoip")) {
			return nil, "Topologia complexa: monitore uma interface de contabilização ou selecione somente WANs simples independentes."
		}
		seen := map[string]bool{n: true}
		for p := l.Parent; p != ""; p = links[p].Parent {
			if seen[p] {
				return nil, "Dependência de interfaces ambígua."
			}
			seen[p] = true
			if selected[p] {
				return nil, "Seleção sobreposta: " + n + " e " + p
			}
		}
	}
	return names, ""
}
func wanDelta(old wanReading, cur wanReading, interval int) (wanRate, bool) {
	a, b := old.Link, cur.Link
	dt := cur.At.Sub(old.At).Seconds()
	if !a.Valid || !b.Valid || !a.Running || !b.Running || a.ID != b.ID || cur.Uptime < old.Uptime || dt <= 0 || dt > float64(interval*3+5) || b.RX < a.RX || b.TX < a.TX || b.RXP < a.RXP || b.TXP < a.TXP {
		return wanRate{}, false
	}
	rx, tx := b.RX-a.RX, b.TX-a.TX
	return wanRate{Name: b.Name, At: cur.At.Unix(), RX: rx, TX: tx, Seconds: dt, Download: float64(rx) * 8 / dt, Upload: float64(tx) * 8 / dt}, true
}
func uptimeSeconds(s string) (int64, bool) {
	if d, e := time.ParseDuration(s); e == nil {
		return int64(d.Seconds()), true
	}
	var total int64
	for _, u := range []struct {
		char string
		sec  int64
	}{{"w", 604800}, {"d", 86400}} {
		if i := strings.Index(s, u.char); i >= 0 {
			n, e := strconv.ParseInt(s[:i], 10, 64)
			if e != nil || n < 0 {
				return 0, false
			}
			total += n * u.sec
			s = s[i+1:]
		}
	}
	if s == "" {
		return total, total > 0
	}
	d, e := time.ParseDuration(s)
	if e != nil {
		return 0, false
	}
	return total + int64(d.Seconds()), true
}
func (w *wanCollector) discover(ctx context.Context, r *router, links map[string]wanLink) (map[string]wanLink, bool) {
	top := true
	for _, q := range []struct{ path, props string }{{"interface/list/member", "list,interface,disabled"}, {"ip/dhcp-client", "interface,disabled,status"}, {"interface/pppoe-client", "name,interface,disabled"}, {"interface/vlan", "name,interface"}, {"ip/address", "interface,address,disabled"}} {
		rows, e := r.read(ctx, "/rest/"+q.path, q.props)
		if e != nil {
			if q.path == "interface/vlan" || q.path == "interface/pppoe-client" {
				top = false
			}
			continue
		}
		for _, v := range rows {
			if rosTrue(v["disabled"]) {
				continue
			}
			n := v["interface"]
			if q.path == "interface/pppoe-client" || q.path == "interface/vlan" {
				n = v["name"]
			}
			l, ok := links[n]
			if !ok {
				continue
			}
			switch q.path {
			case "interface/list/member":
				if strings.EqualFold(v["list"], "WAN") {
					l.Evidence = "Lista WAN"
				}
			case "ip/dhcp-client":
				if l.Evidence == "" {
					l.Evidence = "Cliente DHCP (candidata)"
				}
			case "interface/pppoe-client":
				l.Parent = v["interface"]
				if l.Evidence == "" {
					l.Evidence = "PPPoE (candidata)"
				}
			case "interface/vlan":
				l.Parent = v["interface"]
			case "ip/address":
				if l.Address == "" {
					l.Address = v["address"]
				}
			}
			links[n] = l
		}
	}
	return links, top
}
func (w *wanCollector) flushLocked(ctx context.Context) error {
	if len(w.pending) == 0 {
		return nil
	}
	tx, e := w.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	for _, b := range w.pending {
		if _, e = tx.ExecContext(ctx, "INSERT INTO wan_usage(source,name,bucket,rx,tx,seconds) VALUES(?,?,?,?,?,?) ON CONFLICT(source,name,bucket) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx,seconds=seconds+excluded.seconds", w.source, b.Name, b.At, b.RX, b.TX, b.Seconds); e != nil {
			return e
		}
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM wan_usage WHERE bucket<?", time.Now().Add(-time.Duration(w.settings.Retention)*24*time.Hour).Unix()); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM wan_usage WHERE rowid NOT IN (SELECT rowid FROM wan_usage ORDER BY bucket DESC,rowid DESC LIMIT 150000)"); e != nil {
		return e
	}
	if e = tx.Commit(); e == nil {
		w.pending = map[string]wanBucket{}
	}
	return e
}
func (w *wanCollector) poll(ctx context.Context, a *application) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	defer func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = w.flushLocked(c)
	}()
	var last, flushed time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		w.mu.Lock()
		interval := w.settings.Interval
		w.mu.Unlock()
		if time.Since(last) < time.Duration(interval)*time.Second {
			continue
		}
		last = time.Now()
		a.routerMu.RLock()
		r := a.router
		a.routerMu.RUnlock()
		w.mu.Lock()
		if r != w.router {
			fctx, cancel := context.WithTimeout(ctx, 2*time.Second)
			e := w.flushLocked(fctx)
			cancel()
			if e != nil {
				w.state = "storage_error"
				w.mu.Unlock()
				continue
			}
			w.router = r
			w.source = wanSource(r)
			w.previous = map[string]wanReading{}
			w.rates = map[string]wanRate{}
			w.samples = nil
			w.links = nil
			w.selection = nil
			w.discovery = nil
			w.discoveryAt = time.Time{}
			w.at = time.Time{}
		}
		if r == nil {
			w.state = "unconfigured"
			w.mu.Unlock()
			continue
		}
		gen := w.generation
		needDiscovery := time.Since(w.discoveryAt) > time.Minute
		w.mu.Unlock()
		c, cancel := context.WithTimeout(ctx, 10*time.Second)
		rows, e := r.read(c, "/rest/interface", ".id,name,type,running,disabled,rx-byte,tx-byte,rx-packet,tx-packet")
		// The API may expose performance counters through print directly; otherwise
		// request the fixed read-only print stats operation and merge by name.
		if e == nil {
			missing := false
			for _, l := range parseWANRows(rows) {
				if !l.Valid {
					missing = true
					break
				}
			}
			if missing {
				stats, se := r.read(c, "/rest/interface/stats", "name,rx-byte,tx-byte,rx-packet,tx-packet")
				if se == nil {
					by := map[string]map[string]string{}
					for _, v := range stats {
						by[v["name"]] = v
					}
					for _, v := range rows {
						if st := by[v["name"]]; st != nil {
							for _, k := range []string{"rx-byte", "tx-byte", "rx-packet", "tx-packet"} {
								v[k] = st[k]
							}
						}
					}
				}
			}
		}
		sampledAt := time.Now()
		res, er := r.read(c, "/rest/system/resource", "uptime")
		var uptime int64
		ok := false
		if er == nil && len(res) == 1 {
			uptime, ok = uptimeSeconds(res[0]["uptime"])
		}
		links := parseWANRows(rows)
		var found map[string]wanLink
		top := false
		if e == nil && needDiscovery {
			found, top = w.discover(c, r, parseWANRows(rows))
		}
		cancel()
		a.routerMu.RLock()
		sameRouter := a.router == r
		a.routerMu.RUnlock()
		w.mu.Lock()
		if !sameRouter || gen != w.generation {
			w.mu.Unlock()
			continue
		}
		if e != nil || !ok {
			w.state = "communication_error"
			if time.Since(flushed) >= time.Minute {
				fctx, fc := context.WithTimeout(ctx, 2*time.Second)
				if w.flushLocked(fctx) == nil {
					flushed = time.Now()
				}
				fc()
			}
			w.previous = map[string]wanReading{}
			w.mu.Unlock()
			continue
		}
		if found != nil {
			w.discovery = found
			w.topologyOK = top
			w.discoveryAt = time.Now()
		}
		for n, l := range links {
			if d, ok := w.discovery[n]; ok {
				l.Parent = d.Parent
				l.Evidence = d.Evidence
				l.Address = d.Address
				links[n] = l
			}
		}
		w.links = nil
		for _, l := range links {
			w.links = append(w.links, l)
		}
		sort.Slice(w.links, func(i, j int) bool { return w.links[i].Name < w.links[j].Name })
		names, warn := selectWAN(links, w.settings, w.topologyOK)
		w.warning = warn
		w.selection = names
		at := sampledAt
		w.at = at
		w.rates = map[string]wanRate{}
		next := map[string]wanReading{}
		w.state = "initial"
		if warn != "" {
			w.state = "selection_required"
		}
		for _, n := range names {
			cur := wanReading{links[n], at, uptime}
			next[n] = cur
			if old, ok := w.previous[n]; ok {
				if v, valid := wanDelta(old, cur, interval); valid {
					w.rates[n] = v
					w.samples = append(w.samples, v)
					bucket := at.Unix() / 300 * 300
					k := fmt.Sprintf("%s:%d", n, bucket)
					b := w.pending[k]
					b.Name = n
					b.At = bucket
					b.RX += v.RX
					b.TX += v.TX
					b.Seconds += v.Seconds
					w.pending[k] = b
				}
			}
		}
		w.previous = next
		if len(names) > 0 {
			if len(w.rates) == len(names) {
				w.state = "active"
			} else if len(w.rates) > 0 {
				w.state = "partial"
			} else {
				w.state = "waiting_sample"
				allDown := true
				for _, n := range names {
					if links[n].Running {
						allDown = false
					}
				}
				if allDown {
					w.state = "offline"
				} else {
					valid := false
					for _, n := range names {
						if links[n].Valid {
							valid = true
						}
					}
					if !valid {
						w.state = "counter_unavailable"
						w.warning = "O transporte não retornou contadores completos de bytes e pacotes."
					}
				}
			}
		}
		cutoff := at.Add(-time.Hour).Unix()
		i := 0
		for i < len(w.samples) && w.samples[i].At < cutoff {
			i++
		}
		w.samples = append([]wanRate(nil), w.samples[i:]...)
		if len(w.samples) > 12000 {
			w.samples = w.samples[len(w.samples)-12000:]
		}
		if time.Since(flushed) >= time.Minute || len(w.pending) > 256 {
			fctx, fc := context.WithTimeout(ctx, 2*time.Second)
			if e := w.flushLocked(fctx); e != nil {
				w.state = "storage_error"
				if len(w.pending) > 512 {
					w.pending = map[string]wanBucket{}
					w.warning = "Falha de persistência: amostras antigas descartadas; histórico incompleto."
				}
			} else {
				flushed = at
			}
			fc()
		}
		w.mu.Unlock()
	}
}
func periodStart(period string, now time.Time) (int64, error) {
	switch period {
	case "60s":
		return now.Add(-time.Minute).Unix(), nil
	case "5m":
		return now.Add(-5 * time.Minute).Unix(), nil
	case "1h":
		return now.Add(-time.Hour).Unix(), nil
	case "today":
		loc, e := time.LoadLocation(config("JEKITIK_TIMEZONE", "America/Sao_Paulo"))
		if e != nil {
			return 0, e
		}
		n := now.In(loc)
		return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc).Unix(), nil
	case "7d":
		return now.Add(-7 * 24 * time.Hour).Unix(), nil
	case "30d":
		return now.Add(-30 * 24 * time.Hour).Unix(), nil
	case "24h":
		return now.Add(-24 * time.Hour).Unix(), nil
	case "retained":
		return 0, nil
	}
	return 0, errors.New("período inválido")
}
func (w *wanCollector) snapshot(ctx context.Context, period string) (map[string]any, error) {
	start, e := periodStart(period, time.Now())
	if e != nil {
		return nil, e
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if cutoff := time.Now().Add(-time.Duration(w.settings.Retention) * 24 * time.Hour).Unix(); start < cutoff {
		start = cutoff
	}
	state := w.state
	if !w.at.IsZero() && time.Since(w.at) > time.Duration(w.settings.Interval*3+10)*time.Second && (state == "active" || state == "partial") {
		state = "stale"
	}
	names := map[string]bool{}
	for _, n := range w.selection {
		names[n] = true
	}
	span := int64(300)
	if period == "7d" {
		span = 3600
	} else if period == "30d" || period == "retained" {
		span = 14400
	}
	totals := map[string]wanBucket{}
	history := map[int64]wanBucket{}
	perLink := map[string]wanBucket{}
	add := func(b wanBucket) {
		if !names[b.Name] {
			return
		}
		x := totals[b.Name]
		x.Name = b.Name
		x.RX += b.RX
		x.TX += b.TX
		x.Seconds += b.Seconds
		totals[b.Name] = x
		b.At = b.At / span * span
		key := fmt.Sprintf("%s:%d", b.Name, b.At)
		y := perLink[key]
		y.Name = b.Name
		y.At = b.At
		y.RX += b.RX
		y.TX += b.TX
		y.Seconds += b.Seconds
		perLink[key] = y
	}
	if w.source != "" && period != "60s" && period != "5m" {
		rows, e := w.db.QueryContext(ctx, "SELECT name,(bucket/?)*? AS window,sum(rx),sum(tx),sum(seconds) FROM wan_usage WHERE source=? AND bucket>=? GROUP BY name,window ORDER BY window", span, span, w.source, start/300*300)
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var b wanBucket
			if e = rows.Scan(&b.Name, &b.At, &b.RX, &b.TX, &b.Seconds); e != nil {
				rows.Close()
				return nil, e
			}
			add(b)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return nil, e
		}
	}
	for _, b := range w.pending {
		if b.At >= start/300*300 {
			add(b)
		}
	}
	for _, b := range perLink {
		if b.Seconds <= 0 {
			continue
		}
		y := history[b.At]
		y.At = b.At
		y.RX += b.RX
		y.TX += b.TX
		y.Seconds += b.Seconds
		y.Download += float64(b.RX) * 8 / b.Seconds
		y.Upload += float64(b.TX) * 8 / b.Seconds
		y.Count++
		history[b.At] = y
	}
	buckets := []wanBucket{}
	for _, b := range history {
		buckets = append(buckets, b)
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i].At < buckets[j].At })
	samples := []wanRate{}
	recentStart := start
	if period != "60s" && period != "5m" {
		recentStart = time.Now().Add(-5 * time.Minute).Unix()
	}
	for _, v := range w.samples {
		if names[v.Name] && v.At >= recentStart {
			samples = append(samples, v)
		}
	}
	// Short windows use exact in-memory intervals ending in the period instead of rounded five-minute buckets.
	if period == "60s" || period == "5m" {
		totals = map[string]wanBucket{}
		for _, v := range samples {
			x := totals[v.Name]
			x.Name = v.Name
			x.RX += v.RX
			x.TX += v.TX
			x.Seconds += v.Seconds
			totals[v.Name] = x
		}
		buckets = nil
	}
	return map[string]any{"settings": w.settings, "links": w.links, "selected": w.selection, "rates": w.rates, "samples": samples, "totals": totals, "history": buckets, "state": state, "warning": w.warning, "at": w.at.Unix(), "period": period, "from": start, "bucketSeconds": span}, nil
}
func (a *application) wanAPI(out http.ResponseWriter, r *http.Request) {
	w := a.wan
	if w == nil {
		respond(out, 503, map[string]string{"error": "Coletor WAN indisponível."})
		return
	}
	if r.Method == "POST" {
		var c wanSettings
		if !dnsInput(out, r, &c) {
			return
		}
		if e := validWANSettings(c); e != nil {
			respond(out, 400, map[string]string{"error": e.Error()})
			return
		}
		w.mu.Lock()
		defer w.mu.Unlock()
		links := map[string]wanLink{}
		for _, l := range w.links {
			links[l.Name] = l
		}
		if c.Manual && len(c.Links) > 0 {
			if _, warn := selectWAN(links, c, w.topologyOK); warn != "" {
				respond(out, 400, map[string]string{"error": warn})
				return
			}
		}
		raw, _ := json.Marshal(c)
		if _, e := w.db.ExecContext(r.Context(), "INSERT INTO wan_settings(id,document) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET document=excluded.document", string(raw)); e != nil {
			dnsError(out)
			return
		}
		w.settings = c
		w.generation++
		w.previous = map[string]wanReading{}
		w.rates = map[string]wanRate{}
		w.samples = nil
		w.selection = nil
		w.state = "waiting_sample"
		w.discoveryAt = time.Time{}
		respond(out, 200, map[string]bool{"saved": true})
		return
	}
	p := r.URL.Query().Get("period")
	if p == "" {
		p = "today"
	}
	v, e := w.snapshot(r.Context(), p)
	if e != nil {
		respond(out, 400, map[string]string{"error": "Não foi possível consultar métricas WAN ou período inválido."})
		return
	}
	respond(out, 200, v)
}
