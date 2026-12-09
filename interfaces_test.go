package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMonitoredInterfaces(t *testing.T) {
	t.Setenv("JEKITIK_MANAGED_INTERFACES", "lab")
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected mutation")
		}
		data := map[string]string{"/rest/interface": `[{"name":"lab","type":"vlan","comment":"fixture","dynamic":"false"},{"name":"cap-dynamic","type":"wifi","dynamic":"true"},{"name":"pppoe-dynamic","type":"pppoe-in","dynamic":"true"},{"name":"static-radio","type":"wifi","dynamic":"false"}]`, "/rest/interface/vlan": `[{"name":"lab","vlan-id":"100"}]`, "/rest/ip/address": `[{"interface":"lab","address":"192.0.2.1/24"}]`, "/rest/ipv6/address": `[{"interface":"lab","address":"2001:db8::1/64"}]`}
		w.Write([]byte(data[r.URL.Path]))
	}))
	defer upstream.Close()
	router := &router{endpoint: upstream.URL, client: upstream.Client()}
	inv, err := configuredInventory(db, router)
	if err != nil {
		t.Fatal(err)
	}
	app := application{db: db, router: router, inventory: inv}
	get := httptest.NewRecorder()
	app.interfaces(get, httptest.NewRequest("GET", "/api/interfaces", nil))
	var catalog struct{ Interfaces []monitoredInterface }
	if json.Unmarshal(get.Body.Bytes(), &catalog) != nil || len(catalog.Interfaces) != 2 {
		t.Fatal(get.Body.String())
	}
	if catalog.Interfaces[1].Name!="static-radio"{t.Fatal("static interface hidden or dynamic interface exposed")}
	for _,name:=range []string{"cap-dynamic","pppoe-dynamic"}{
		w:=httptest.NewRecorder()
		app.interfaces(w,httptest.NewRequest("POST","/api/interfaces",strings.NewReader(`{"name":"`+name+`","enabled":true}`)))
		if w.Code!=400||inv.managed[name]{t.Fatal("dynamic interface accepted")}
	}
	link := catalog.Interfaces[0]
	if !link.Enabled || link.VLAN != "100" || link.IPv4[0] != "192.0.2.0/24" || link.IPv6[0] != "2001:db8::/64" {
		t.Fatal(link)
	}
	for range 2 {
		w := httptest.NewRecorder()
		app.interfaces(w, httptest.NewRequest("POST", "/api/interfaces", strings.NewReader(`{"name":"lab","enabled":false}`)))
		if w.Code != 200 {
			t.Fatal(w.Body.String())
		}
	}
	restarted, err := configuredInventory(db, router)
	if err != nil || restarted.managed["lab"] {
		t.Fatal("selection was not persisted", err)
	}
}
