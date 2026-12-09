package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/net/publicsuffix"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const listMaxBytes = 8 << 20
const listMaxDomains = 150000
const listTotalDomains = 250000

// Small initial verified subset; full source is optional. No rules enabled by default.
var seedCategories = map[string][]string{
	"Conteúdo adulto":         {"pornhub.com", "xvideos.com", "xnxx.com", "xhamster.com", "redtube.com", "youporn.com", "tube8.com", "spankbang.com", "brazzers.com", "porntrex.com"},
	"Apostas e jogos de azar": {"bet365.com", "betano.com", "sportingbet.com", "betfair.com", "stake.com", "blaze.com", "1xbet.com", "888casino.com", "pokerstars.com"},
}

type listSource struct {
	ID                           int64
	Name, Category, URL, License string
	Enabled                      bool
	Hours                        int
	Updated, Attempt             int64
	Error                        string
	Count, Duplicates, Discarded int
	Previous                     bool
}
type listRow struct {
	Source       listSource
	Text, Backup string
}
type listIndex struct {
	domains  map[string]uint32
	coverage map[string]int
}

func categoryBit(c string) uint32 {
	for i, v := range dnsCategories {
		if c == v {
			return 1 << i
		}
	}
	return 0
}
func buildListIndex(rows []listRow) (*listIndex, error) {
	x := &listIndex{domains: map[string]uint32{}, coverage: map[string]int{}}
	for _, c := range dnsCategories {
		x.coverage[c] = 0
	}

	for c, ds := range seedCategories {
		for _, d := range ds {
			x.domains[d] |= categoryBit(c)
		}
	}
	count := 0
	for _, r := range rows {
		if !r.Source.Enabled {
			continue
		}
		bit := categoryBit(r.Source.Category)
		if bit == 0 {
			return nil, errors.New("categoria inválida na base")
		}
		for _, d := range strings.Split(r.Text, "\n") {
			if d == "" {
				continue
			}
			count++
			if count > listTotalDomains {
				return nil, errors.New("limite global de 250 mil registros ativos")
			}
			x.domains[d] |= bit
		}
	}
	coverageDomains := map[string]uint32{}
	for k, b := range x.domains {
		coverageDomains[k] = b
	}
	for _, a := range dnsCatalog {
		for _, d := range a.Domains {
			coverageDomains[d] |= categoryBit(a.Category)
		}
	}
	for _, bits := range coverageDomains {
		for i, c := range dnsCategories {
			if bits&(1<<i) != 0 {
				x.coverage[c]++
			}
		}
	}
	return x, nil
}
func (x *listIndex) bits(name string) uint32 {
	if x == nil {
		return 0
	}
	var b uint32
	for {
		b |= x.domains[name]
		i := strings.IndexByte(name, '.')
		if i < 0 {
			break
		}
		name = name[i+1:]
	}
	return b
}
func (st *resolverState) classify(name string) dnsDomain {
	d := classifyDomain(name)
	if d.App != "" {
		return d
	}
	b := st.Lists.bits(name)
	for i, c := range dnsCategories {
		if b&(1<<i) != 0 {
			d.Category = c
			break
		}
	}
	return d
}
func (st *resolverState) matches(d dnsDomain, rules []dnsRule) []dnsRule {
	bits := st.Lists.bits(d.Domain) | categoryBit(d.Category)
	out := make([]dnsRule, 0)
	for _, r := range rules {
		if r.Kind == "category" {
			if bits&categoryBit(r.Target) != 0 {
				out = append(out, r)
			}
		} else if (r.Kind == "domain" && r.Target == d.Domain) || (r.Kind == "suffix" && domainWithin(d.Domain, r.Target)) || (r.Kind == "app" && r.Target == d.App) {
			out = append(out, r)
		}
	}
	return out
}
func parseListDetailed(raw []byte) (string, int, int, int, error) {
	if len(raw) > listMaxBytes {
		return "", 0, 0, 0, errors.New("lista excede 8 MiB")
	}
	seen := map[string]bool{}
	dup, discarded := 0, 0
	scan := bufio.NewScanner(bytes.NewReader(raw))
	scan.Buffer(make([]byte, 4096), 16384)
	for scan.Scan() {
		line := strings.TrimSpace(strings.SplitN(scan.Text(), "#", 2)[0])
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) > 1 {
			ip, e := netip.ParseAddr(f[0])
			if e != nil || !(ip.IsUnspecified() || ip.IsLoopback()) {
				return "", 0, 0, 0, errors.New("formato hosts inválido")
			}
			f = f[1:]
		}
		for _, v := range f {
			n, e := normalizeDomain(v)
			if e != nil {
				if v == "localhost" || v == "localhost.localdomain" || v == "ip6-localhost" || v == "ip6-loopback" || v == "ip6-allnodes" || v == "ip6-allrouters" || v == "broadcasthost" {
					continue
				}
				return "", 0, 0, 0, errors.New("registro inválido; use hosts ou domínios ASCII")
			}
			if n == "localhost.localdomain" || n == "localdomain.localhost" || n == "broadcasthost.localdomain" {
				continue
			}
			suffix, _ := publicsuffix.PublicSuffix(n)
			if n == suffix {
				discarded++
				if discarded > 1000 {
					return "", 0, 0, 0, errors.New("muitos sufixos públicos inválidos")
				}
				continue
			}
			if seen[n] {
				dup++
				continue
			}
			seen[n] = true
			if len(seen) > listMaxDomains {
				return "", 0, 0, 0, errors.New("limite de 150 mil domínios por lista")
			}
		}
	}
	if e := scan.Err(); e != nil {
		return "", 0, 0, 0, e
	}
	if len(seen) == 0 {
		return "", 0, 0, 0, errors.New("lista vazia; versão anterior preservada")
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	if discarded > max(1, len(names)/100) {
		return "", 0, 0, 0, errors.New("proporção excessiva de sufixos públicos inválidos")
	}
	return strings.Join(names, "\n"), len(names), dup, discarded, nil
}

func parseList(raw []byte) (string, int, int, error) {
	v, n, d, _, e := parseListDetailed(raw)
	return v, n, d, e
}

var deniedListNetworks = []netip.Prefix{netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48")}

func publicListIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, p := range deniedListNetworks {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}
func listURL(raw string) (*url.URL, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.Fragment != "" || u.RawQuery != "" || (u.Port() != "" && u.Port() != "443") {
		return nil, errors.New("use URL HTTPS pública sem credenciais, query ou fragmento, porta 443")
	}
	if _, e := netip.ParseAddr(u.Hostname()); e == nil {
		return nil, errors.New("use hostname público, não IP")
	}
	if _, e := normalizeDomain(u.Hostname()); e != nil {
		return nil, errors.New("hostname inválido")
	}
	return u, nil
}
func fetchList(ctx context.Context, raw string) ([]byte, error) {
	u, e := listURL(raw)
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ips, e := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname())
	if e != nil || len(ips) == 0 {
		return nil, errors.New("não foi possível resolver a fonte")
	}
	for _, ip := range ips {
		if !publicListIP(ip) {
			return nil, errors.New("fonte resolve para endereço não público")
		}
	}
	tr := &http.Transport{DisableCompression: true, DisableKeepAlives: true, DialContext: func(c context.Context, network, addr string) (net.Conn, error) {
		host, port, e := net.SplitHostPort(addr)
		if e != nil || !strings.EqualFold(host, u.Hostname()) || port != "443" {
			return nil, errors.New("destino não autorizado")
		}
		var err error
		for _, ip := range ips {
			conn, e := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(c, network, net.JoinHostPort(ip.String(), "443"))
			if e == nil {
				return conn, nil
			}
			err = e
		}
		return nil, err
	}, TLSHandshakeTimeout: 4 * time.Second, ResponseHeaderTimeout: 5 * time.Second, MaxResponseHeaderBytes: 32768}
	defer tr.CloseIdleConnections()
	cl := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirecionamento não permitido") }}
	req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Accept", "text/plain, application/octet-stream")
	res, e := cl.Do(req)
	if e != nil {
		return nil, errors.New("download HTTPS falhou")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.ContentLength > listMaxBytes {
		return nil, fmt.Errorf("fonte indisponível ou grande demais (HTTP %d)", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, listMaxBytes+1))
	if e != nil || len(b) > listMaxBytes {
		return nil, errors.New("download incompleto ou acima do limite")
	}
	return b, nil
}
func readListRows(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, metadataOnly ...bool) ([]listRow, error) {
	query := "SELECT id,meta,content,backup FROM dns_external_lists ORDER BY id"
	if len(metadataOnly) > 0 && metadataOnly[0] {
		query = "SELECT id,meta,'',CASE WHEN backup<>'' THEN '1' ELSE '' END FROM dns_external_lists ORDER BY id"
	}
	rows, e := db.QueryContext(ctx, query)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []listRow{}
	for rows.Next() {
		var r listRow
		var id int64
		var meta string
		if e = rows.Scan(&id, &meta, &r.Text, &r.Backup); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(meta), &r.Source); e != nil {
			return nil, e
		}
		r.Source.ID = id
		r.Source.Previous = r.Backup != ""
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *dnsResolver) indexLocked(ctx context.Context) (*listIndex, error) {
	if x := s.listIndex.Load(); x != nil {
		return x, nil
	}
	rows, e := readListRows(ctx, s.db)
	if e != nil {
		return nil, e
	}
	x, e := buildListIndex(rows)
	if e == nil {
		s.listIndex.Store(x)
	}
	return x, e
}

// All list edits serialize; commit DB and publish a new immutable policy snapshot while holding resolver lock.
func (s *dnsResolver) putList(ctx context.Context, r listRow, remove bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if remove {
		_, e = tx.ExecContext(ctx, "DELETE FROM dns_external_lists WHERE id=?", r.Source.ID)
	} else {
		raw, _ := json.Marshal(r.Source)
		if r.Source.ID == 0 {
			_, e = tx.ExecContext(ctx, "INSERT INTO dns_external_lists(meta,content,backup) VALUES(?,?,?)", string(raw), r.Text, r.Backup)
		} else {
			_, e = tx.ExecContext(ctx, "UPDATE dns_external_lists SET meta=?,content=?,backup=? WHERE id=?", string(raw), r.Text, r.Backup, r.Source.ID)
		}
	}
	if e != nil {
		return e
	}
	rows, e := readListRows(ctx, tx)
	if e != nil {
		return e
	}
	if len(rows) > 8 {
		return errors.New("limite de 8 fontes")
	}
	total, stored := 0, 0
	for _, v := range rows {
		total += v.Source.Count
		stored += len(v.Text) + len(v.Backup)
	}
	if stored > 32<<20 {
		return errors.New("limite de 32 MiB de bases e backups")
	}
	if total > listTotalDomains {
		return errors.New("limite global de 250 mil registros cadastrados")
	}
	x, e := buildListIndex(rows)
	if e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	s.listIndex.Store(x)
	if old := s.current.Load(); old != nil {
		next := *old
		next.Lists = x
		s.current.Store(&next)
	}
	s.cacheMu.Lock()
	s.cache = map[string]cachedDNS{}
	s.cacheMu.Unlock()
	return nil
}
func validateSource(v listSource) error {
	if strings.TrimSpace(v.Name) == "" || len(v.Name) > 80 || len(v.License) > 120 || strings.TrimSpace(v.License) == "" || categoryBit(v.Category) == 0 || v.Category == "Não classificados" || v.Hours < 0 || v.Hours > 168 {
		return errors.New("nome, categoria, licença e intervalo 0–168 h válidos são obrigatórios")
	}
	if v.URL != "" {
		_, e := listURL(v.URL)
		return e
	}
	if v.Hours != 0 {
		return errors.New("atualização automática exige URL")
	}
	return nil
}
func (s *dnsResolver) updateList(ctx context.Context, r listRow, raw []byte) error {
	var e error
	if raw == nil {
		raw, e = fetchList(ctx, r.Source.URL)
	}
	if e == nil {
		var text string
		var n, d, discarded int
		text, n, d, discarded, e = parseListDetailed(raw)
		if e == nil && raw != nil && r.Source.ID != 0 && r.Source.URL != "" && r.Source.Count > 100 && n < r.Source.Count/2 {
			e = errors.New("redução superior a 50%; confirme substituição em nova fonte")
		}
		if e == nil {
			r.Backup = r.Text
			r.Text = text
			r.Source.Count = n
			r.Source.Duplicates = d
			r.Source.Discarded = discarded
			r.Source.Updated = time.Now().Unix()
			r.Source.Attempt = r.Source.Updated
			r.Source.Error = ""
			e = s.putList(ctx, r, false)
			if e == nil {
				return nil
			}
		}
	}
	if r.Source.ID != 0 {
		rows, re := readListRows(ctx, s.db, true)
		if re == nil {
			for _, old := range rows {
				if old.Source.ID == r.Source.ID {
					old.Source.Attempt = time.Now().Unix()
					old.Source.Error = e.Error()
					meta, _ := json.Marshal(old.Source)
					_, _ = s.db.ExecContext(ctx, "UPDATE dns_external_lists SET meta=? WHERE id=?", string(meta), old.Source.ID)
					break
				}
			}
		}
	}
	return e
}
func (s *dnsResolver) listWorker(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if !s.listsMu.TryLock() {
				continue
			}
			rows, e := readListRows(ctx, s.db, true)
			if e == nil {
				for _, r := range rows {
					v := r.Source
					if v.Enabled && v.Hours > 0 && v.URL != "" && time.Now().Unix()-max(v.Attempt, v.Updated) >= int64(v.Hours)*3600 {
						all, err := readListRows(ctx, s.db)
						if err == nil {
							for _, full := range all {
								if full.Source.ID == v.ID {
									_ = s.updateList(ctx, full, nil)
									break
								}
							}
						}
						break
					}
				}
			}
			s.listsMu.Unlock()
		}
	}
}
func (a *application) dnsLists(w http.ResponseWriter, r *http.Request) {
	s := a.resolver
	if s == nil {
		dnsError(w)
		return
	}
	if r.Method == "GET" {
		if id := r.URL.Query().Get("id"); id != "" {
			n, e := strconv.ParseInt(id, 10, 64)
			if e != nil || n <= 0 {
				respond(w, 400, map[string]string{"error": "ID inválido"})
				return
			}
			var raw string
			if e = s.db.QueryRowContext(r.Context(), "SELECT content FROM dns_external_lists WHERE id=?", n).Scan(&raw); e != nil {
				respond(w, 404, map[string]string{"error": "Lista não encontrada"})
				return
			}
			offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
			ds := strings.Split(raw, "\n")
			if offset < 0 || offset >= len(ds) {
				offset = 0
			}
			end := min(offset+100, len(ds))
			respond(w, 200, map[string]any{"domains": ds[offset:end], "total": len(ds), "offset": offset})
			return
		}
		rows, e := readListRows(r.Context(), s.db, true)
		if e != nil {
			dnsError(w)
			return
		}
		meta := []listSource{}
		for _, v := range rows {
			meta = append(meta, v.Source)
		}
		s.mu.Lock()
		idx, e := s.indexLocked(r.Context())
		s.mu.Unlock()
		if e != nil {
			dnsError(w)
			return
		}
		respond(w, 200, map[string]any{"sources": meta, "coverage": idx.coverage, "maxDomains": listTotalDomains})
		return
	}
	var in struct {
		Action  string
		Source  listSource
		Text    string
		Confirm bool
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, listMaxBytes+65536))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF || !in.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme a alteração e forneça parâmetros válidos."})
		return
	}
	if !s.listsMu.TryLock() {
		respond(w, 409, map[string]string{"error": "Outra atualização de lista está em andamento."})
		return
	}
	defer s.listsMu.Unlock()
	rows, e := readListRows(r.Context(), s.db)
	if e != nil {
		dnsError(w)
		return
	}
	var row listRow
	for _, v := range rows {
		if v.Source.ID == in.Source.ID {
			row = v
			break
		}
	}
	if in.Source.ID != 0 && row.Source.ID == 0 {
		respond(w, 404, map[string]string{"error": "Fonte não encontrada."})
		return
	}
	switch in.Action {
	case "save":
		v := in.Source
		if e = validateSource(v); e == nil {
			v.ID = row.Source.ID
			v.Count = row.Source.Count
			v.Duplicates = row.Source.Duplicates
			v.Discarded = row.Source.Discarded
			v.Updated = row.Source.Updated
			v.Attempt = row.Source.Attempt
			v.Error = row.Source.Error
			urlChanged := v.URL != row.Source.URL
			row.Source = v
			if in.Text != "" {
				e = s.updateList(r.Context(), row, []byte(in.Text))
			} else if row.Text == "" || urlChanged {
				e = s.updateList(r.Context(), row, nil)
			} else {
				e = s.putList(r.Context(), row, false)
			}
		}
	case "refresh":
		if row.Source.ID == 0 || row.Source.URL == "" {
			e = errors.New("fonte HTTPS necessária")
		} else {
			e = s.updateList(r.Context(), row, nil)
		}
	case "rollback":
		if row.Source.ID == 0 || row.Backup == "" {
			e = errors.New("sem versão anterior")
		} else {
			old := row.Text
			row.Text = row.Backup
			row.Backup = old
			row.Source.Count = len(strings.Split(row.Text, "\n"))
			row.Source.Duplicates = 0
			row.Source.Discarded = 0
			row.Source.Updated = time.Now().Unix()
			row.Source.Error = ""
			e = s.putList(r.Context(), row, false)
		}
	case "delete":
		if row.Source.ID == 0 {
			e = errors.New("fonte inválida")
		} else {
			e = s.putList(r.Context(), row, true)
		}
	default:
		e = errors.New("ação inválida")
	}
	if e != nil {
		respond(w, 400, map[string]string{"error": e.Error()})
		return
	}
	respond(w, 200, map[string]bool{"saved": true})
}
