package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestInitialInventoryWizard(t *testing.T) {
	t.Setenv("JEKITIK_MANAGED_INTERFACES", "")
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var partial atomic.Bool
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected RouterOS mutation")
		}
		switch r.URL.Path {
		case "/rest/interface":
			w.Write([]byte("[{\"name\":\"lab\",\"type\":\"vlan\",\"comment\":\"Laboratório\",\"dynamic\":\"false\"},{\"name\":\"dynamic\",\"dynamic\":\"true\"}]"))
		case "/rest/ip/arp":
			w.Write([]byte("[{\"interface\":\"lab\",\"status\":\"reachable\",\"mac-address\":\"02:00:00:00:00:01\",\"address\":\"192.0.2.2\"}]"))
		case "/rest/ip/dhcp-server/lease":
			if partial.Load() {
				w.WriteHeader(503)
				return
			}
			fallthrough
		default:
			w.Write([]byte("[]"))
		}
	}))
	defer upstream.Close()
	rt := &router{endpoint: upstream.URL, client: upstream.Client()}
	inv, e := configuredInventory(db, rt)
	if e != nil {
		t.Fatal(e)
	}
	if e = initInventorySetup(db, inv); e != nil {
		t.Fatal(e)
	}
	a := application{db: db, router: rt, inventory: inv, secure: true}
	call := func(method, body string) (int, inventorySetupStatus) {
		w := httptest.NewRecorder()
		a.inventorySetupAPI(w, httptest.NewRequest(method, "/api/inventory/setup", strings.NewReader(body)))
		var s inventorySetupStatus
		_ = json.Unmarshal(w.Body.Bytes(), &s)
		return w.Code, s
	}
	if !a.inventorySetupRequired() {
		t.Fatal("fresh install skipped")
	}
	if code, s := call("GET", ""); code != 200 || s.Monitored != 0 || s.State != "selection" {
		t.Fatal(code, s)
	}
	if code, _ := call("POST", `{"Action":"start"}`); code != 409 {
		t.Fatal("empty scope accepted", code)
	}
	selectIface := func(enabled bool) {
		w := httptest.NewRecorder()
		body := "{\"name\":\"lab\",\"enabled\":" + map[bool]string{true: "true", false: "false"}[enabled] + "}"
		a.interfaces(w, httptest.NewRequest("POST", "/api/interfaces", strings.NewReader(body)))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	selectIface(true)
	if code, s := call("POST", `{"Action":"start"}`); code != 200 || s.State != "waiting" {
		t.Fatal(code, s)
	}
	if code, _ := call("POST", `{"Action":"finish"}`); code != 409 {
		t.Fatal("premature completion", code)
	}
	inv.syncOnce(t.Context())
	if code, s := call("GET", ""); code != 200 || s.State != "connected" || s.Found != 1 {
		t.Fatal(code, s)
	}
	selectIface(false)
	selectIface(true)
	if code, s := call("GET", ""); code != 200 || s.State != "selection" || s.StartedAt != 0 {
		t.Fatal("old result reused", code, s)
	}
	partial.Store(true)
	if code, _ := call("POST", `{"Action":"start"}`); code != 200 {
		t.Fatal(code)
	}
	inv.syncOnce(t.Context())
	if code, s := call("GET", ""); code != 200 || s.State != "partial" || s.Found != 1 {
		t.Fatal(code, s)
	}
	if code, _ := call("POST", `{"Action":"finish"}`); code != 409 {
		t.Fatal("partial silently accepted", code)
	}
	if code, s := call("POST", `{"Action":"finish","AcceptFailure":true}`); code != 200 || s.Required || s.State != "complete" {
		t.Fatal(code, s)
	}
	if a.inventorySetupRequired() {
		t.Fatal("wizard not completed")
	}
	// Restart preserves the scope and completion, even if the selected interface is later disabled.
	selectIface(false)
	restarted, e := configuredInventory(db, rt)
	if e != nil {
		t.Fatal(e)
	}
	if e = initInventorySetup(db, restarted); e != nil {
		t.Fatal(e)
	}
	a.inventory = restarted
	if a.inventorySetupRequired() {
		t.Fatal("completed setup reopened")
	}
	w := httptest.NewRecorder()
	a.syncStatus(w, httptest.NewRequest("GET", "/api/sync", nil))
	var info struct {
		Monitored        int
		RouterConfigured bool
	}
	if json.Unmarshal(w.Body.Bytes(), &info) != nil || info.Monitored != 0 || !info.RouterConfigured {
		t.Fatal(w.Body.String())
	}
}
func TestPartialInventoryPreservesEvidence(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	inv := inventory{db: db}
	now := time.Now().UTC().Add(-time.Hour)
	old := map[string]observation{
		"02:00:00:00:00:01": {Hostname: "fixture", Vendor: "fixture-vendor", Addresses: []string{"192.0.2.1"}, Interfaces: []string{"lab"}, SSIDs: []string{"Rede"}, VLANs: []string{"10"}, WiFi: &wifiObservation{SSID: "Rede", Radio: "radio1", Seen: now}},
		"02:00:00:00:00:02": {Hostname: "ausente na parcial"},
	}
	if e = inv.save(t.Context(), old, true, now); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("UPDATE devices SET overrides=? WHERE mac=?", `{"name":"Preservado"}`, "02:00:00:00:00:01"); e != nil {
		t.Fatal(e)
	}
	fresh := map[string]observation{"02:00:00:00:00:01": {Addresses: []string{"192.0.2.3"}, Interfaces: []string{"lab"}}, "02:00:00:00:00:03": {Hostname: "novo"}}
	if e = inv.save(t.Context(), fresh, false, time.Now().UTC()); e != nil {
		t.Fatal(e)
	}
	var raw, overrides string
	var online bool
	if e = db.QueryRow("SELECT observed,overrides,online FROM devices WHERE mac='02:00:00:00:00:01'").Scan(&raw, &overrides, &online); e != nil {
		t.Fatal(e)
	}
	var got observation
	if json.Unmarshal([]byte(raw), &got) != nil || got.Hostname != "fixture" || got.Vendor != "fixture-vendor" || got.WiFi == nil || got.WiFi.SSID != "Rede" || len(got.Addresses) != 2 || !online || !strings.Contains(overrides, "Preservado") {
		t.Fatal(raw, overrides)
	}
	var n int
	if e = db.QueryRow("SELECT count(*) FROM devices WHERE online=1").Scan(&n); e != nil || n != 3 {
		t.Fatal(n, e)
	}
	if e = inv.save(t.Context(), fresh, true, time.Now().UTC()); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow("SELECT online FROM devices WHERE mac='02:00:00:00:00:02'").Scan(&online); e != nil || online {
		t.Fatal("complete scan didn't expire old record", e)
	}
}
