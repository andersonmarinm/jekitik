package main

import (
	"crypto/x509"
	"encoding/json"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestR25PublicNoticeRouting(t *testing.T) {
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := newDNSResolver(db, "127.0.0.2", "0", "0")
	c := defaultResolverConfig()
	c.Mode = "filter"
	c.Block = "notice"
	s.current.Store(&resolverState{Config: c, ACL: []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}, Rules: []dnsRule{{"domain", "blocked.example", "block"}, {"category", "Redes sociais", "block"}}})
	a := application{db: db, resolver: s, secure: true, certificate: &x509.Certificate{DNSNames: []string{"portal.example"}}}
	h := a.handler()
	for _, tc := range []struct {
		url, lang, body string
		status          int
	}{
		{"https://blocked.example/", "pt-BR", "Acesso bloqueado", 403},
		{"https://blocked.example/", "en-US", "Access blocked", 403},
		{"https://www.instagram.com/", "es-ES", "Acceso bloqueado", 403},
		{"https://portal.example/blocked", "en", "Access blocked", 403},
		{"https://portal.example/api/dns/log", "en", "", 401},
		{"https://portal.example/api/releases", "en", "", 401},
	} {
		r := httptest.NewRequest("GET", tc.url, nil)
		r.RemoteAddr = "192.0.2.10:12345"
		r.Header.Set("Accept-Language", tc.lang)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) || w.Header().Get("Location") != "" || w.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s: %d %s", tc.url, w.Code, w.Body.String())
		}
	}
	r := httptest.NewRequest("GET", "https://portal.example/blocked", nil)
	r.RemoteAddr = "198.51.100.5:12345"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatal("notice ACL", w.Code)
	}
	if s.blockedNoticeHost(httptest.NewRequest("GET", "http://allowed.example/", nil)) {
		t.Fatal("allowed host matched")
	}
}

func TestR25ManualRuleAtomicEdit(t *testing.T) {
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := application{db: db}
	call := func(body string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		a.dnsRuleChange(w, httptest.NewRequest("POST", "/api/dns/rules", strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%d != %d: %s", w.Code, want, w.Body.String())
		}
	}
	call(`{"Kind":"domain","Target":"Old.example","Decision":"block","ManualCreate":true}`, 200)
	call(`{"Kind":"domain","Target":"old.example","Decision":"allow","ManualCreate":true}`, 409)
	call(`{"Kind":"domain","Target":"occupied.example","Decision":"allow","ManualCreate":true}`, 200)
	call(`{"Kind":"domain","Target":"occupied.example","Decision":"allow","PreviousTarget":"old.example","ExpectedDecision":"block"}`, 409)
	call(`{"Kind":"domain","Target":"new.example","Decision":"allow","PreviousTarget":"old.example","ExpectedDecision":"allow"}`, 409)
	call(`{"Kind":"domain","Target":"new.example","Decision":"allow","PreviousTarget":"old.example","ExpectedDecision":"block"}`, 200)
	var n int
	if err = db.QueryRow("SELECT count(*) FROM dns_rules WHERE target='old.example'").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	var decision string
	if err = db.QueryRow("SELECT decision FROM dns_rules WHERE target='new.example'").Scan(&decision); err != nil || decision != "allow" {
		t.Fatal(decision, err)
	}
	call(`{"Kind":"domain","Target":"new.example","Decision":"delete","PreviousTarget":"new.example","ExpectedDecision":"allow"}`, 200)
	if err = db.QueryRow("SELECT count(*) FROM dns_rules").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err = db.QueryRow("SELECT count(*) FROM dns_audit").Scan(&n); err != nil || n != 5 {
		t.Fatal("audit", n, err)
	}
}
func TestR25DNSDrillDown(t *testing.T) {
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := application{db: db}
	now := time.Now().Unix()
	for _, v := range []struct {
		at                       int64
		client, domain, decision string
		cached                   int
	}{{now, "192.0.2.1", "one.example", "allow", 1}, {now, "192.0.2.2", "one.example", "would_block", 0}, {now, "192.0.2.1", "two.example", "block", 0}, {now - 7200, "192.0.2.3", "old.example", "block", 1}} {
		if _, err = db.Exec("INSERT INTO dns_query_events(at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached) VALUES(?,?,?,'','','A',?,'',0,2,?)", v.at, v.client, v.domain, v.decision, v.cached); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		q              string
		events, groups int
	}{{"period=1h&decision=block", 1, 0}, {"period=1h&decision=allow", 2, 0}, {"period=1h&cached=1", 1, 0}, {"period=1h&group=domain", 0, 2}, {"period=1h&group=client", 0, 2}} {
		w := httptest.NewRecorder()
		a.dnsLog(w, httptest.NewRequest("GET", "/api/dns/log?"+tc.q, nil))
		var v struct{ Events, Groups []json.RawMessage }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || len(v.Events) != tc.events || len(v.Groups) != tc.groups {
			t.Fatalf("%s: %d %s", tc.q, w.Code, w.Body.String())
		}
	}
}
