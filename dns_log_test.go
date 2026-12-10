package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
)

func TestDNSLogPagination(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a := application{db: db}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 230; i++ {
		decision := "allow"
		if i%2 == 0 {
			decision = "block"
		}
		if i == 229 {
			decision = "would_block"
		}
		if _, e = tx.Exec("INSERT INTO dns_query_events(at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached) VALUES(1,'192.0.2.1','example.org','','','A',?,'',0,1,0)", decision); e != nil {
			t.Fatal(e)
		}
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	type page struct {
		Events []struct {
			ID           int64
			Decision     string
			RuleEligible bool
		}
		Next int64
	}
	call := func(q string) (int, page) {
		w := httptest.NewRecorder()
		a.dnsLog(w, httptest.NewRequest("GET", "/api/dns/log?"+q, nil))
		var p page
		_ = json.Unmarshal(w.Body.Bytes(), &p)
		return w.Code, p
	}
	code, p := call("decision=block")
	if code != 200 || len(p.Events) != 100 || p.Next == 0 {
		t.Fatal(code, p.Next, len(p.Events))
	}
	for _, v := range p.Events {
		if v.Decision != "block" || !v.RuleEligible {
			t.Fatal(v)
		}
	}
	code, p2 := call(fmt.Sprintf("decision=block&before=%d", p.Next))
	if code != 200 || len(p2.Events) != 15 || p2.Next != 0 || p2.Events[0].ID >= p.Next {
		t.Fatal(code, p2)
	}
	if code, p = call("decision=allow&q=example.org"); code != 200 || len(p.Events) != 100 || p.Events[0].Decision != "would_block" {
		t.Fatal(code, p)
	}
	if code, p = call("q=missing"); code != 200 || len(p.Events) != 0 {
		t.Fatal(code, p)
	}
	if code, _ = call("decision=invalid"); code != 400 {
		t.Fatal(code)
	}
	if code, _ = call("before=-1"); code != 400 {
		t.Fatal(code)
	}
	var n int
	if e = db.QueryRow("SELECT count(*) FROM dns_query_events").Scan(&n); e != nil || n != 230 {
		t.Fatal(n, e)
	}
}
