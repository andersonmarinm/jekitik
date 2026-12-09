package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWANSelectionAndDelta(t *testing.T) {
	links := map[string]wanLink{"ether1": {Name: "ether1", Type: "ether", Evidence: "Lista WAN"}, "pppoe1": {Name: "pppoe1", Type: "pppoe-out", Parent: "ether1", Evidence: "Lista WAN"}, "ether2": {Name: "ether2", Type: "ether", Evidence: "Lista WAN"}}
	c := wanSettings{Interval: 5, Retention: 30}
	if names, w := selectWAN(links, c, true); len(names) != 0 || w == "" {
		t.Fatal("duplicate accounting accepted")
	}
	c.Manual = true
	c.Links = []wanChoice{{Name: "pppoe1"}, {Name: "ether2"}}
	if names, w := selectWAN(links, c, true); len(names) != 2 || w != "" {
		t.Fatal(names, w)
	}
	if _, w := selectWAN(links, c, false); w == "" {
		t.Fatal("incomplete topology accepted")
	}
	c.Links = []wanChoice{{Name: "ether1"}, {Name: "pppoe1"}}
	if _, w := selectWAN(links, c, true); w == "" {
		t.Fatal("manual overlap accepted")
	}
	now := time.Now()
	old := wanReading{wanLink{Name: "ether1", ID: "*1", Valid: true, Running: true, RX: 1000, TX: 2000, RXP: 5, TXP: 6}, now, 100}
	cur := old
	cur.At = now.Add(4 * time.Second)
	cur.Uptime = 104
	cur.Link.RX = 3000
	cur.Link.TX = 3000
	cur.Link.RXP = 10
	cur.Link.TXP = 8
	rate, ok := wanDelta(old, cur, 5)
	if !ok || rate.Download != 4000 || rate.Upload != 2000 || rate.RX != 2000 {
		t.Fatal(rate, ok)
	}
	for _, change := range []func(*wanReading){func(v *wanReading) { v.Link.RX = 5 }, func(v *wanReading) { v.Uptime = 1 }, func(v *wanReading) { v.At = now.Add(40 * time.Second) }, func(v *wanReading) { v.Link.Running = false }, func(v *wanReading) { v.Link.ID = "*2" }, func(v *wanReading) { v.Link.Valid = false }} {
		v := cur
		change(&v)
		if _, ok := wanDelta(old, v, 5); ok {
			t.Fatal("invalid delta")
		}
	}
	if n, ok := uptimeSeconds("1w2d3h4m5s"); !ok || n != 788645 {
		t.Fatal(n, ok)
	}
	if _, ok := uptimeSeconds("invalid"); ok {
		t.Fatal("invalid uptime")
	}
}

type wanFixture struct{ n atomic.Int64 }

func (f *wanFixture) read(ctx context.Context, path, props string) ([]map[string]string, error) {
	switch path {
	case "/rest/interface":
		return []map[string]string{{".id": "*1", "name": "wan1", "type": "ether", "running": "true"}, {".id": "*2", "name": "wan2", "type": "ether", "running": "true"}, {".id": "*3", "name": "lan", "type": "ether", "running": "true"}}, nil
	case "/rest/interface/stats":
		n := f.n.Add(1)
		out := []map[string]string{}
		for i, name := range []string{"wan1", "wan2", "lan"} {
			x := n * int64(i+1)
			out = append(out, map[string]string{"name": name, "rx-byte": fmt.Sprint(x * 1000), "tx-byte": fmt.Sprint(x * 500), "rx-packet": fmt.Sprint(x * 10), "tx-packet": fmt.Sprint(x * 5)})
		}
		return out, nil
	case "/rest/system/resource":
		return []map[string]string{{"uptime": "1d2h3m4s"}}, nil
	case "/rest/interface/list/member":
		return []map[string]string{{"list": "WAN", "interface": "wan1"}, {"list": "WAN", "interface": "wan2"}}, nil
	case "/rest/interface/vlan", "/rest/interface/pppoe-client", "/rest/ip/dhcp-client", "/rest/ip/address":
		return []map[string]string{}, nil
	}
	return nil, fmt.Errorf("unexpected path %s", path)
}
func TestWANCollectorSharedAndHistory(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	w := newWAN(db)
	f := &wanFixture{}
	a := &application{db: db, router: &router{transport: f, protocol: "fixture"}, wan: w}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); w.poll(ctx, a) }()
	defer func() { cancel(); <-done }()
	deadline := time.Now().Add(12 * time.Second)
	var v map[string]any
	for time.Now().Before(deadline) {
		v, e = w.snapshot(ctx, "60s")
		if e != nil {
			t.Fatal(e)
		}
		if v["state"] == "active" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if v["state"] != "active" {
		t.Fatal(v)
	}
	rates := v["rates"].(map[string]wanRate)
	if len(rates) != 2 || rates["wan1"].RX != 1000 || rates["wan2"].RX != 2000 {
		t.Fatal(rates)
	}
	before := f.n.Load()
	for i := 0; i < 5; i++ {
		v, e = w.snapshot(ctx, "today")
		if e != nil {
			t.Fatal(e)
		}
		if len(v["totals"].(map[string]wanBucket)) != 2 {
			t.Fatal(v)
		}
	}
	if f.n.Load() != before {
		t.Fatal("HTTP query polled router")
	}
	cancel()
	<-done
	w.mu.Lock()
	if e = w.flushLocked(context.Background()); e != nil {
		w.mu.Unlock()
		t.Fatal(e)
	}
	w.mu.Unlock()
	var count, sum int
	if e = db.QueryRow("SELECT count(*),sum(rx) FROM wan_usage").Scan(&count, &sum); e != nil || count < 2 || sum != 3000 {
		t.Fatal(count, sum, e)
	}
}
func TestDNSDashboardFullHistory(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	now := time.Now().Unix()
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 350; i++ {
		decision := "allow"
		if i%5 == 0 {
			decision = "block"
		} else if i%5 == 1 {
			decision = "would_block"
		}
		if _, e = tx.Exec("INSERT INTO dns_query_events(at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached) VALUES(?,?,?,?,?,?,?,?,?,?,?)", now, "192.168.1.5", "www.youtube.com", "YouTube", "Streaming de vídeo", "A", decision, "", 0, 5, 0); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = tx.Exec("INSERT INTO dns_query_events(at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached) VALUES(?,?,?,?,?,?,?,?,?,?,?)", now-90000, "192.168.1.6", "instagram.com", "Instagram", "Redes sociais", "A", "allow", "", 0, 10, 0); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	v, e := dnsDashboardMetrics(context.Background(), db, now-3600)
	if e != nil {
		t.Fatal(e)
	}
	if v["total"] != int64(350) || v["allowed"] != int64(280) || v["blocked"] != int64(70) || v["wouldBlock"] != int64(70) || v["retainedFirst"] != now-90000 {
		t.Fatal(v)
	}
	apps := v["apps"].([]dnsMetric)
	if len(apps) != 1 || apps[0].Total != 350 {
		t.Fatal(apps)
	}
}
func TestWANStatsFixedReadOnlyREST(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/rest/interface/print" {
			t.Errorf("bad request %s %s", r.Method, r.URL.Path)
		}
		var x map[string]string
		_ = json.NewDecoder(r.Body).Decode(&x)
		if _, ok := x["stats"]; !ok || x[".proplist"] != "name,rx-byte" {
			t.Errorf("bad payload %v", x)
		}
		_, _ = w.Write([]byte("[{\"name\":\"wan1\",\"rx-byte\":\"100\"}]"))
	}))
	defer srv.Close()
	r := &router{endpoint: srv.URL, client: srv.Client()}
	rows, e := r.read(context.Background(), "/rest/interface/stats", "name,rx-byte")
	if e != nil || rows[0]["rx-byte"] != "100" {
		t.Fatal(rows, e)
	}
	if !strings.Contains(sshReadCommand("/rest/interface/stats", "name,rx-byte"), "/interface/print stats as-value") || sshReadCommand("/rest/interface/stats", "name; reboot") != "" {
		t.Fatal("unsafe stats command")
	}
}
