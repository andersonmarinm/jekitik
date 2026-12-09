package main

import (
	"context"
	"github.com/miekg/dns"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestR12SpecificityAndSchedule(t *testing.T) {
	loc, e := time.LoadLocation("America/Sao_Paulo")
	if e != nil {
		t.Fatal(e)
	}
	c := defaultResolverConfig()
	c.Mode = "filter"
	c.ACL = []string{"192.168.1.0/24"}
	c.Upstreams = []string{"1.1.1.1:53"}
	c.Scoped = []scopedDNSRule{{"192.168.1.0/24", "category", "Redes sociais", "allow"}, {"192.168.1.10/32", "app", "Instagram", "block"}}
	c.Scheduled = []scheduledDNSRule{{"192.168.1.10/32", "app", "Instagram", "allow", []int{1}, "22:00", "02:00"}}
	c, acl, e := validateResolver(c, netip.MustParseAddr("192.168.1.2"))
	if e != nil {
		t.Fatal(e)
	}
	st := &resolverState{Config: c, ACL: acl, Location: loc, Rules: []dnsRule{{"category", "Streaming de vídeo", "allow"}, {"app", "YouTube", "block"}, {"domain", "www.youtube.com", "allow"}}}
	a := netip.MustParseAddr("192.168.1.10")
	b := netip.MustParseAddr("192.168.1.11")
	cases := []struct {
		n     string
		ip    netip.Addr
		when  time.Time
		block bool
	}{
		{"www.instagram.com", a, time.Date(2026, 12, 7, 21, 59, 0, 0, loc), true},
		{"www.instagram.com", a, time.Date(2026, 12, 7, 22, 0, 0, 0, loc), false},
		{"www.instagram.com", a, time.Date(2026, 12, 8, 1, 59, 0, 0, loc), false},
		{"www.instagram.com", a, time.Date(2026, 12, 8, 2, 0, 0, 0, loc), true},
		{"www.instagram.com", b, time.Date(2026, 12, 8, 2, 0, 0, 0, loc), false},
		{"m.youtube.com", b, time.Now(), true}, {"www.youtube.com", b, time.Now(), false}, {"notyoutube.com", b, time.Now(), false}}
	for _, x := range cases {
		if v, p := st.policy(x.n, x.ip, x.when); v != x.block {
			t.Fatalf("%s %s %v: %v %s", x.n, x.ip, x.when, v, p)
		}
	}
	c.Scheduled[0].CIDR = "0.0.0.0/0"
	if _, _, e = validateResolver(c, netip.MustParseAddr("192.168.1.2")); e == nil {
		t.Fatal("public schedule accepted")
	}
}
func TestR12WireAppPolicies(t *testing.T) {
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
		rr, _ := dns.NewRR(q.Question[0].Name + " 60 IN A 192.0.2.8")
		r.Answer = []dns.RR{rr}
		_ = w.WriteMsg(r)
	})}
	go upstream.ActivateAndServe()
	defer upstream.Shutdown()
	free := func() string {
		l, e := net.Listen("tcp", "127.0.0.2:0")
		if e != nil {
			t.Fatal(e)
		}
		defer l.Close()
		_, p, _ := net.SplitHostPort(l.Addr().String())
		return p
	}
	s := newDNSResolver(db, "127.0.0.2", free(), free())
	defer s.close()
	ctx := context.Background()
	c := defaultResolverConfig()
	c.Mode = "monitor"
	c.ACL = []string{"127.0.0.0/8"}
	c.Upstreams = []string{up.LocalAddr().String()}
	c.Scoped = []scopedDNSRule{{"127.0.0.1/32", "app", "Instagram", "block"}, {"127.0.0.1/32", "app", "YouTube", "allow"}, {"127.0.0.3/32", "app", "Instagram", "allow"}, {"127.0.0.3/32", "app", "YouTube", "block"}}
	if e = s.applyDesired(ctx, c, "test"); e != nil {
		t.Fatal(e)
	}
	q := func(src, proto, name string, want int) {
		t.Helper()
		m := new(dns.Msg)
		m.SetQuestion(name, dns.TypeA)
		d := &net.Dialer{Timeout: time.Second}
		if proto == "tcp" {
			d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(src)}
		} else {
			d.LocalAddr = &net.UDPAddr{IP: net.ParseIP(src)}
		}
		r, _, e := (&dns.Client{Net: proto, Dialer: d, Timeout: time.Second}).Exchange(m, net.JoinHostPort(s.bind, s.port))
		if e != nil || r.Rcode != want {
			t.Fatalf("%s %s %s %v %v", src, proto, name, r, e)
		}
	}
	q("127.0.0.1", "udp", "www.instagram.com.", dns.RcodeSuccess)
	select {
	case ev := <-s.events:
		if ev.Decision != "would_block" || !strings.Contains(ev.Policy, "Instagram") {
			t.Fatal(ev)
		}
	case <-time.After(time.Second):
		t.Fatal("event missing")
	}
	c.Mode = "filter"
	if e = s.applyDesired(ctx, c, "test"); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"udp", "tcp"} {
		q("127.0.0.1", p, "www.instagram.com.", dns.RcodeNameError)
		q("127.0.0.1", p, "www.youtube.com.", dns.RcodeSuccess)
		q("127.0.0.3", p, "www.instagram.com.", dns.RcodeSuccess)
		q("127.0.0.3", p, "www.youtube.com.", dns.RcodeNameError)
	}
	// Change policy in-place; previous cache must not bypass the new decision.
	c.Scoped[1].Decision = "block"
	if e = s.applyDesired(ctx, c, "test"); e != nil {
		t.Fatal(e)
	}
	q("127.0.0.1", "tcp", "www.youtube.com.", dns.RcodeNameError)
	// Preserve actual filtered mode and scoped rules through reload.
	s.close()
	s2 := newDNSResolver(db, s.bind, s.port, s.noticePort)
	defer s2.close()
	if e = s2.load(ctx); e != nil || !s2.live.Load() {
		t.Fatal(e)
	}
	s = s2
	q("127.0.0.1", "udp", "www.youtube.com.", dns.RcodeNameError)
}
