package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeeklySimulation(t *testing.T) {
	id := "one"
	c := scheduleConfig{Groups: []scheduleGroup{{"Lab", []string{id}}}, Assignments: []scheduleAssignment{{Profile: "Noite", Group: "Lab"}}, Rules: []scheduleRule{{Profile: "Noite", Action: "block", Days: []int{1}, Start: "22:00", End: "06:00"}}}
	monday := time.Date(2026, 12, 7, 22, 0, 0, 0, scheduleZone)
	c.Rules = append(c.Rules, scheduleRule{Profile: "Noite", Action: "allow", From: monday.Add(time.Hour), Until: monday.Add(2 * time.Hour)})
	if !c.valid(map[string]bool{id: true}) {
		t.Fatal("agenda válida rejeitada")
	}
	rules := c.rulesFor(id)
	if effective(rules, monday) != "block" || effective(rules, monday.Add(time.Hour)) != "allow" || effective(rules, monday.Add(3*time.Hour)) != "block" || effective(rules, monday.Add(8*time.Hour)) != "default" {
		t.Fatal("virada do dia ou exceção")
	}
	if len(c.rulesFor("other")) != 0 || len(c.rulesFor("")) != 0 {
		t.Fatal("grupo incorreto")
	}
	p := preview(rules, monday)
	if len(p) < 4 || !p[1].At.Equal(monday.Add(time.Hour)) || p[1].Action != "allow" {
		t.Fatal(p)
	}
}
func TestLongInventoryRecovery(t *testing.T) {
	var failed atomic.Bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failed.Load() {
			w.WriteHeader(503)
			return
		}
		if r.URL.Path == "/rest/ip/arp" {
			json.NewEncoder(w).Encode([]map[string]string{{"interface": "lab", "status": "reachable", "mac-address": "02:00:00:00:00:01", "address": "192.0.2.2"}})
			return
		}
		w.Write([]byte("[]"))
	}))
	defer srv.Close()
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	inv := inventory{db: db, router: &router{endpoint: srv.URL, client: srv.Client()}, managed: map[string]bool{"lab": true}}
	for n := range 130 {
		failed.Store(n == 0 || n == 65)
		inv.syncOnce(t.Context())
		if failed.Load() && inv.state != "error" || !failed.Load() && inv.state != "connected" {
			t.Fatal(n, inv.state)
		}
		if n == 65 {
			var online int
			if db.QueryRow("select online from devices").Scan(&online) != nil || online != 1 {
				t.Fatal("inventário perdido")
			}
		}
	}
	var count int
	if db.QueryRow("select count(*) from sync_runs").Scan(&count) != nil || count != 120 {
		t.Fatal(count)
	}
	if endpointResult(routerHTTPError(503)) != "http_503" {
		t.Fatal("diagnóstico HTTP")
	}
}
