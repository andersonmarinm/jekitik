package main

import (
	"context"
	"fmt"
	"github.com/miekg/dns"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestR14ListParserAndSSRF(t *testing.T) {
	text, n, dup, e := parseList([]byte("# source\n0.0.0.0 example.org\n127.0.0.1 localhost\nEXAMPLE.ORG.\nfoo.example.net\n"))
	if e != nil || n != 2 || dup != 1 || text != "example.org\nfoo.example.net" {
		t.Fatal(n, dup, e)
	}
	for _, raw := range []string{"", "com", "co.uk", "https://example.org/a", "192.168.1.1 example.org", "example.org\ninvalid", "foo.example.org\n\x00"} {
		if _, _, _, e := parseList([]byte(raw)); e == nil {
			t.Fatalf("invalid list accepted: %q", raw)
		}
	}
	for _, ip := range []string{"127.0.0.1", "10.1.1.1", "169.254.169.254", "100.64.1.2", "::1", "::ffff:10.0.0.1", "fc00::1", "fe80::1", "2001:db8::1", "64:ff9b::a00:1", "203.0.113.1"} {
		if publicListIP(netip.MustParseAddr(ip)) {
			t.Fatal("private/reserved allowed", ip)
		}
	}
	for _, u := range []string{"http://example.org/a", "https://127.0.0.1/a", "https://example.org:8443/a", "https://u:p@example.org/a", "https://example.org/a?token=x", "https://example.org/a#x"} {
		if _, e := listURL(u); e == nil {
			t.Fatal("invalid URL", u)
		}
	}
	if !publicListIP(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("public IP denied")
	}
}
func TestR14ListsWireAndTelemetry(t *testing.T) {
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
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); s.eventWorker(ctx) }()
	defer func() { s.close(); cancel(); <-done }()
	c := defaultResolverConfig()
	c.Mode = "monitor"
	c.ACL = []string{"127.0.0.1/32"}
	c.Upstreams = []string{up.LocalAddr().String()}
	c.Block = "notice"
	if _, e = db.Exec("INSERT INTO dns_rules(kind,target,decision) VALUES('category','Conteúdo adulto','block'),('category','Apostas e jogos de azar','block'),('category','Streaming de vídeo','block')"); e != nil {
		t.Fatal(e)
	}
	if e = s.applyDesired(ctx, c, "test"); e != nil {
		t.Fatal(e)
	}
	c.Mode = "filter"
	if e = s.applyDesired(ctx, c, "test"); e != nil {
		t.Fatal(e)
	}
	query := func(src, proto, name, want string, rcode int) {
		t.Helper()
		q := new(dns.Msg)
		q.SetQuestion(dns.Fqdn(name), dns.TypeA)
		d := &net.Dialer{}
		if proto == "udp" {
			d.LocalAddr = &net.UDPAddr{IP: net.ParseIP(src)}
		} else {
			d.LocalAddr = &net.TCPAddr{IP: net.ParseIP(src)}
		}
		r, _, e := (&dns.Client{Net: proto, Dialer: d, Timeout: time.Second}).Exchange(q, net.JoinHostPort(s.bind, s.port))
		if e != nil || r.Rcode != rcode {
			t.Fatal(name, e, r)
		}
		if want != "" && (len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != want) {
			t.Fatal(name, r)
		}
	}
	for _, p := range []string{"udp", "tcp"} {
		query("127.0.0.1", p, "pornhub.com", "127.0.0.2", 0)
		query("127.0.0.1", p, "bet365.com", "127.0.0.2", 0)
		query("127.0.0.1", p, "www.youtube.com", "127.0.0.2", 0)
		query("127.0.0.1", p, "example.org", "192.0.2.8", 0)
	}
	query("127.0.0.3", "udp", "example.org", "", dns.RcodeRefused)
	row := listRow{Source: listSource{Name: "Fixture", Category: "Conteúdo adulto", License: "test", Enabled: true}}
	if e = s.updateList(ctx, row, []byte("test.example.org\nother.example.net")); e != nil {
		t.Fatal(e)
	}
	query("127.0.0.1", "udp", "www.test.example.org", "127.0.0.2", 0)
	query("127.0.0.1", "udp", "nottest.example.org", "192.0.2.8", 0)
	rows, e := readListRows(ctx, db)
	if e != nil || len(rows) != 1 {
		t.Fatal(e, len(rows))
	}
	if e = s.updateList(ctx, rows[0], []byte("")); e == nil {
		t.Fatal("empty update accepted")
	}
	query("127.0.0.1", "tcp", "test.example.org", "127.0.0.2", 0)
	if _, e = db.Exec("INSERT INTO dns_rules(kind,target,decision) VALUES('domain','test.example.org','allow')"); e != nil {
		t.Fatal(e)
	}
	if e = s.refreshRules(ctx); e != nil {
		t.Fatal(e)
	}
	query("127.0.0.1", "tcp", "test.example.org", "192.0.2.8", 0)
	rows, e = readListRows(ctx, db)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.updateList(ctx, rows[0], []byte("new.example.org")); e != nil {
		t.Fatal(e)
	}
	query("127.0.0.1", "tcp", "new.example.org", "127.0.0.2", 0)
	query("127.0.0.1", "tcp", "other.example.net", "192.0.2.8", 0)
	deadline := time.Now().Add(3 * time.Second)
	for s.telemetry.Written.Load() < 14 && time.Now().Before(deadline) {
		time.Sleep(30 * time.Millisecond)
	}
	if s.telemetry.Received.Load() != 15 || s.telemetry.ACLRefused.Load() != 1 || s.telemetry.Blocked.Load() != 9 || s.telemetry.Written.Load() != 14 || s.telemetry.PersistenceFailures.Load() != 0 {
		t.Fatal(s.telemetryData())
	}
	rows, e = readListRows(ctx, db)
	if e != nil || !rows[0].Source.Previous {
		t.Fatal(e)
	}
	// Independent snapshot after restarting the resolver loads persistent list data.
	s2 := newDNSResolver(db, "127.0.0.2", free(), free())
	defer s2.close()
	if e = s2.load(ctx); e != nil {
		t.Fatal(e)
	}
	st := s2.current.Load()
	if b, _ := st.policy("new.example.org", netip.MustParseAddr("127.0.0.1"), time.Now()); !b {
		t.Fatal("list not restored")
	}
}
func TestR14SourceFiles(t *testing.T) {
	dir := os.Getenv("JEKITIK_R14_LIST_FIXTURES")
	if dir == "" {
		t.Skip("arquivos externos opcionais; teste local separado")
	}
	for _, f := range []string{"nsfw.txt", "gambling.txt"} {
		raw, e := os.ReadFile(filepath.Join(dir, f))
		if e != nil {
			t.Fatal(e)
		}
		text, n, dup, discarded, e := parseListDetailed(raw)
		if e != nil || n < 1000 {
			t.Fatal(f, n, e)
		}
		t.Log(f, n, dup, discarded, len(text))
	}
}
func BenchmarkR14ListIndex(b *testing.B) {
	for _, n := range []int{10000, 50000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var s strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&s, "d%d.example.org\n", i)
			}
			x, e := buildListIndex([]listRow{{Source: listSource{Category: "Conteúdo adulto", Enabled: true}, Text: s.String()}})
			if e != nil {
				b.Fatal(e)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = x.bits("www.d9999.example.org")
			}
		})
	}
}

func TestR14LiveHTTPSImport(t *testing.T) {
	if os.Getenv("JEKITIK_R14_LIVE_SOURCE") != "1" {
		t.Skip("download externo opcional; teste local separado")
	}
	ctx := context.Background()
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	s := newDNSResolver(db, "127.0.0.2", "1053", "1080")
	for _, p := range []struct{ file, cat string }{{"nsfw-onlydomains.txt", "Conteúdo adulto"}, {"gambling.mini-onlydomains.txt", "Apostas e jogos de azar"}} {
		r := listRow{Source: listSource{Name: p.file, Category: p.cat, License: "GPL-3.0", URL: "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/" + p.file, Enabled: true, Hours: 24}}
		begin := time.Now()
		if e = s.updateList(ctx, r, nil); e != nil {
			t.Fatal(e)
		}
		t.Log(p.cat, s.listIndex.Load().coverage[p.cat], "domínios", time.Since(begin))
	}
}

func BenchmarkR14ListBuild(b *testing.B) {
	for _, n := range []int{10000, 50000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var s strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&s, "d%d.example.org\n", i)
			}
			raw := []byte(s.String())
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				text, count, _, e := parseList(raw)
				if e != nil || count != n {
					b.Fatal(e, count)
				}
				_, e = buildListIndex([]listRow{{Source: listSource{Category: "Conteúdo adulto", Enabled: true}, Text: text}})
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
