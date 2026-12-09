package main

import (
	"context"
	"github.com/miekg/dns"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestResolverACLAndPolicy(t *testing.T) {
	c := defaultResolverConfig()
	c.Mode = "monitor"
	c.ACL = []string{"0.0.0.0/0"}
	c.Upstreams = []string{"192.168.1.1:53"}
	if _, _, e := validateResolver(c, netip.MustParseAddr("192.168.1.2")); e == nil {
		t.Fatal("open resolver")
	}
	c.ACL = []string{"192.168.1.0/24"}
	c.Upstreams = []string{"192.168.1.2:53"}
	if _, _, e := validateResolver(c, netip.MustParseAddr("192.168.1.2")); e == nil {
		t.Fatal("upstream loop")
	}
	c.Upstreams = []string{"192.168.1.1:53"}
	c.Mode = "filter"
	c.Routes = []dnsRoute{{"corp.example", []string{"192.168.2.1:53"}}}
	c, acl, e := validateResolver(c, netip.MustParseAddr("192.168.1.2"))
	if e != nil {
		t.Fatal(e)
	}
	st := &resolverState{Config: c, ACL: acl, Rules: []dnsRule{{"category", "Redes sociais", "block"}, {"domain", "allowed.example", "allow"}}}
	if !st.allowed(netip.MustParseAddr("192.168.1.5")) || st.allowed(netip.MustParseAddr("8.8.8.8")) {
		t.Fatal("ACL")
	}
	if b, _ := st.decision("www.instagram.com"); !b {
		t.Fatal("category policy")
	}
	if st.servers("host.corp.example")[0] != "192.168.2.1:53" {
		t.Fatal("conditional forward")
	}
	r := new(dns.Msg)
	rr, _ := dns.NewRR("allowed.example. 60 IN CNAME www.instagram.com.")
	r.Answer = []dns.RR{rr}
	if b, _ := aliasBlocked(st, r); !b {
		t.Fatal("alias bypass")
	}
}
func TestResolverWireAndNotice(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	up, e := net.ListenPacket("udp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	upstream := &dns.Server{PacketConn: up, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		r := new(dns.Msg)
		r.SetReply(q)
		r.RecursionAvailable = true
		rr, _ := dns.NewRR(q.Question[0].Name + " 60 IN A 192.0.2.8")
		r.Answer = []dns.RR{rr}
		_ = w.WriteMsg(r)
	})}
	go upstream.ActivateAndServe()
	defer upstream.Shutdown()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := strings.Split(l.Addr().String(), ":")[1]
	l.Close()
	s := newDNSResolver(db, "127.0.0.2", port, "0")
	defer s.close()
	c := defaultResolverConfig()
	c.Mode = "monitor"
	c.ACL = []string{"127.0.0.0/8"}
	c.Upstreams = []string{up.LocalAddr().String()}
	c.Block = "notice"
	if e = s.configure(context.Background(), c, true); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("INSERT INTO dns_rules VALUES('suffix','blocked.example','block')"); e != nil {
		t.Fatal(e)
	}
	if e = s.refreshRules(context.Background()); e != nil {
		t.Fatal(e)
	}
	addr := net.JoinHostPort("127.0.0.2", port)
	query := func(name, network string, typ uint16) *dns.Msg {
		t.Helper()
		q := new(dns.Msg)
		q.SetQuestion(name, typ)
		r, _, e := (&dns.Client{Net: network, Timeout: 2 * time.Second}).Exchange(q, addr)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	for _, n := range []string{"udp", "tcp"} {
		r := query("blocked.example.", n, dns.TypeA)
		if len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != "192.0.2.8" {
			t.Fatal("monitor should allow")
		}
	}
	c.Mode = "filter"
	if e = s.configure(context.Background(), c, true); e != nil {
		t.Fatal(e)
	}
	r := query("blocked.example.", "udp", dns.TypeA)
	if len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != "127.0.0.2" {
		t.Fatal("notice sinkhole")
	}
	if r = query("blocked.example.", "tcp", dns.TypeAAAA); len(r.Answer) != 0 {
		t.Fatal("AAAA leak")
	}
	if r = query("allowed.example.", "udp", dns.TypeA); len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != "192.0.2.8" {
		t.Fatal("allowed")
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "http://blocked.example/", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	s.blockPage(rec, req)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "Acesso bloqueado") {
		t.Fatal("notice")
	}
	if len(s.events) < 4 {
		t.Fatal("real wire events missing")
	}
}

func TestResolverTwoSourcesHTTPAndEvents(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	u, e := net.ListenPacket("udp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	calls := atomic.Int64{}
	upstream := &dns.Server{PacketConn: u, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		calls.Add(1)
		r := new(dns.Msg)
		r.SetReply(q)
		r.RecursionAvailable = true
		rr, _ := dns.NewRR(q.Question[0].Name + " 60 IN A 192.0.2.8")
		r.Answer = []dns.RR{rr}
		_ = w.WriteMsg(r)
	})}
	go upstream.ActivateAndServe()
	defer upstream.Shutdown()
	freePort := func() string {
		l, e := net.Listen("tcp", "127.0.0.2:0")
		if e != nil {
			t.Fatal(e)
		}
		defer l.Close()
		_, port, _ := net.SplitHostPort(l.Addr().String())
		return port
	}
	s := newDNSResolver(db, "127.0.0.2", freePort(), freePort())
	ctx, cancel := context.WithCancel(context.Background())
	defer func() { s.close(); cancel() }()
	go s.eventWorker(ctx)
	c := defaultResolverConfig()
	c.Mode = "monitor"
	c.ACL = []string{"127.0.0.0/8"}
	c.Upstreams = []string{u.LocalAddr().String()}
	c.Block = "notice"
	c.Scoped = []scopedDNSRule{{"127.0.0.1/32", "suffix", "test.example", "block"}, {"127.0.0.3/32", "suffix", "test.example", "allow"}}
	if e = s.configure(ctx, c, true); e != nil {
		t.Fatal(e)
	}
	c.Mode = "filter"
	if e = s.configure(ctx, c, true); e != nil {
		t.Fatal(e)
	}
	query := func(src, network string) *dns.Msg {
		t.Helper()
		q := new(dns.Msg)
		q.SetQuestion("test.example.", dns.TypeA)
		d := &net.Dialer{Timeout: time.Second}
		if network == "tcp" {
			d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(src)}
		} else {
			d.LocalAddr = &net.UDPAddr{IP: net.ParseIP(src)}
		}
		r, _, e := (&dns.Client{Net: network, Dialer: d, Timeout: time.Second}).Exchange(q, net.JoinHostPort(s.bind, s.port))
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	for _, proto := range []string{"udp", "tcp"} {
		allowed := query("127.0.0.3", proto)
		if len(allowed.Answer) != 1 || allowed.Answer[0].(*dns.A).A.String() != "192.0.2.8" {
			t.Fatal("allowed source")
		}
		blocked := query("127.0.0.1", proto)
		if len(blocked.Answer) != 1 || blocked.Answer[0].(*dns.A).A.String() != "127.0.0.2" {
			t.Fatal("blocked source")
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("cache or blocked forwarding: %d upstream calls", calls.Load())
	}
	req, _ := http.NewRequest("GET", "http://"+net.JoinHostPort(s.bind, s.noticePort)+"/", nil)
	req.Host = "test.example"
	client := &http.Client{Transport: &http.Transport{Proxy: nil}, Timeout: 2 * time.Second}
	res, e := client.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := io.ReadAll(res.Body)
	res.Body.Close()
	if e != nil || res.StatusCode != 403 || !strings.Contains(string(raw), "Acesso bloqueado") || !strings.Contains(string(raw), "test.example") {
		t.Fatal("HTTP aviso real")
	}
	deadline := time.Now().Add(3 * time.Second)
	var count, blocked, allowed, cache int
	for time.Now().Before(deadline) {
		e = db.QueryRow("SELECT count(*),COALESCE(sum(decision='block'),0),COALESCE(sum(decision='allow'),0),COALESCE(sum(cached),0) FROM dns_query_events").Scan(&count, &blocked, &allowed, &cache)
		if e == nil && count >= 4 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if count != 4 || blocked != 2 || allowed != 2 || cache != 1 {
		t.Fatalf("history %d %d %d %d", count, blocked, allowed, cache)
	}
	s.close()
	persisted, e := readResolverConfig(db)
	if e != nil || persisted.Mode != "filter" || len(persisted.Scoped) != 2 {
		t.Fatal("persisted config")
	}
}
func TestResolverTCPFallback(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	u, e := net.ListenPacket("udp", l.Addr().String())
	if e != nil {
		l.Close()
		t.Fatal(e)
	}
	us := &dns.Server{PacketConn: u, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		r := new(dns.Msg)
		r.SetReply(q)
		r.Truncated = true
		_ = w.WriteMsg(r)
	})}
	ts := &dns.Server{Listener: l, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		r := new(dns.Msg)
		r.SetReply(q)
		rr, _ := dns.NewRR(q.Question[0].Name + " 60 IN AAAA 2001:db8::1")
		r.Answer = []dns.RR{rr}
		_ = w.WriteMsg(r)
	})}
	go us.ActivateAndServe()
	defer us.Shutdown()
	go ts.ActivateAndServe()
	defer ts.Shutdown()
	s := newDNSResolver(nil, "127.0.0.2", "53", "80")
	st := &resolverState{Config: resolverConfig{Mode: "monitor", Upstreams: []string{l.Addr().String()}}}
	q := new(dns.Msg)
	q.SetQuestion("test.example.", dns.TypeAAAA)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	r, _ := s.resolve(ctx, st, q, "test.example")
	if r.Truncated || len(r.Answer) != 1 || r.Answer[0].(*dns.AAAA).AAAA.String() != "2001:db8::1" {
		t.Fatal("fallback TCP")
	}
}
