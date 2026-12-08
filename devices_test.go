package main

import (
	"database/sql"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestInventoryLifecycle(t *testing.T) {
	fixtures := map[string]string{
		"/rest/ip/dhcp-server":                    `[{"name":"LAN","interface":"vlan10"}]`,
		"/rest/interface/vlan":                    `[{"name":"vlan10","vlan-id":"10"}]`,
		"/rest/ip/dhcp-server/lease":              `[{"active-server":"LAN","status":"bound","active-address":"192.0.2.4","active-mac-address":"00:11:22:33:44:55","host-name":"notebook"}]`,
		"/rest/ip/arp":                            `[{"address":"192.0.2.99","mac-address":"00:11:22:33:44:66","interface":"wan","status":"reachable"},{"address":"192.0.2.7","mac-address":"00:11:22:33:44:55","interface":"vlan10","status":"reachable"},{"address":"192.0.2.7","mac-address":"00:11:22:33:44:55","interface":"vlan10","status":"reachable"}]`,
		"/rest/ipv6/neighbor":                     `[{"address":"2001:db8::4","mac-address":"00:11:22:33:44:55","interface":"vlan10","status":"reachable"},{"address":"2001:db8::7","mac-address":"00:11:22:33:44:55","interface":"vlan10","status":"reachable"}]`,
		"/rest/interface/wifi/registration-table": `[{"mac-address":"02:11:22:33:44:55","interface":"vlan10","ssid":"Rede de teste"}]`,
	}
	var failed atomic.Bool
	var changed atomic.Bool
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Error("RouterOS mutation attempted")
		}
		if failed.Load() {
			http.Error(w, "offline", http.StatusServiceUnavailable)
			return
		}
		if fixture, ok := fixtures[r.URL.Path]; ok {
			if changed.Load() && r.URL.Path == "/rest/ip/dhcp-server/lease" {
				fixture = strings.ReplaceAll(fixture, "192.0.2.4", "192.0.2.44")
			}
			fmt.Fprint(w, fixture)
			return
		}
		http.NotFound(w, r)
	}))
	defer upstream.Close()

	t.Setenv("JEKITIK_ROUTER_URL", upstream.URL)
	t.Setenv("JEKITIK_ROUTER_USER", "reader-fixture")
	t.Setenv("JEKITIK_ROUTER_PASSWORD", "password-fixture")
	t.Setenv("JEKITIK_ROUTER_CA", "")
	client, err := configuredRouter()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.read(t.Context(), "/rest/ip/arp", ""); err == nil {
		t.Fatal("untrusted certificate was accepted")
	}
	ca := filepath.Join(t.TempDir(), "fixture.pem")
	if err := os.WriteFile(ca, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: upstream.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JEKITIK_ROUTER_CA", ca)
	client, err = configuredRouter()
	if err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	oui, err := readOUI(strings.NewReader("Registry,Assignment,Organization Name\nMA-L,001122,Example\nMA-L,021122,Ignored\n"))
	if err != nil {
		t.Fatal(err)
	}
	i := &inventory{db: db, router: client, managed: map[string]bool{"vlan10": true}, oui: oui}
	rows, partial, err := i.discover(t.Context())
	if err != nil || partial || len(rows) != 2 {
		t.Fatalf("scan: count %d, partial %v, error %v", len(rows), partial, err)
	}
	const mac = "00:11:22:33:44:55"
	record := rows[mac]
	if record.Vendor != "Example" || record.Hostname != "notebook" || len(record.Addresses) != 4 || len(record.VLANs) != 1 || record.VLANs[0] != "10" {
		t.Fatalf("unexpected observation: %#v", record)
	}
	if row := rows["02:11:22:33:44:55"]; !row.Private || row.Vendor != "" || len(row.SSIDs) != 1 || row.SSIDs[0] != "Rede de teste" {
		t.Fatalf("incorrect private MAC attribution: %#v", row)
	}
	now := time.Now().UTC()
	if err := i.save(t.Context(), rows, true, now); err != nil {
		t.Fatal(err)
	}
	var id string
	var firstSeen int64
	if err := db.QueryRow("SELECT id,first_seen FROM device_identity WHERE mac=?", mac).Scan(&id, &firstSeen); err != nil || id == "" || firstSeen != now.Unix() {
		t.Fatalf("identity missing: %v", err)
	}
	app := &application{db: db, inventory: i}
	handler := app.handler()
	url := "http://127.0.0.1:8080"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", url+"/api/devices", nil))
	if w.Code != 401 {
		t.Fatalf("inventory exposed: %d", w.Code)
	}
	if err := app.issueSession(t.Context(), httptest.NewRecorder(), "admin", true, make([]byte, 16), make([]byte, 32)); err != nil {
		t.Fatal(err)
	}
	cookieResponse := httptest.NewRecorder()
	if err := app.issueSession(t.Context(), cookieResponse, "admin", false, nil, nil); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", url+"/api/devices/"+id, strings.NewReader(`{"name":"Notebook do escritório","kind":"desktop"}`))
	request.Header.Set("Origin", url)
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(cookieResponse.Result().Cookies()[0])
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, request)
	if w.Code != 200 {
		t.Fatalf("update: %d %s", w.Code, w.Body)
	}
	if err := i.save(t.Context(), nil, false, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var online bool
	if err := db.QueryRow("SELECT online FROM devices WHERE mac=?", mac).Scan(&online); err != nil || !online {
		t.Fatal("partial observation marked device offline")
	}
	if err := i.save(t.Context(), nil, true, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var overrides string
	if err := db.QueryRow("SELECT online,overrides FROM devices WHERE mac=?", mac).Scan(&online, &overrides); err != nil || online || !strings.Contains(overrides, "Notebook do escritório") {
		t.Fatal("offline transition did not preserve manual identification")
	}
	failed.Store(true)
	if _, _, err := i.discover(t.Context()); err == nil {
		t.Fatal("RouterOS outage was ignored")
	}
	failed.Store(false)
	changed.Store(true)
	recovered, partial, err := i.discover(t.Context())
	if err != nil || partial || len(recovered[mac].Addresses) != 4 {
		t.Fatalf("recovery failed: %v", err)
	}
	if err := i.save(t.Context(), recovered, true, now.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var nextID, observed string
	var nextFirstSeen int64
	if err := db.QueryRow(`SELECT i.id,i.first_seen,d.observed,d.online,d.overrides FROM device_identity i JOIN devices d ON d.mac=i.mac WHERE i.mac=?`, mac).Scan(&nextID, &nextFirstSeen, &observed, &online, &overrides); err != nil ||
		nextID != id || nextFirstSeen != firstSeen || !online || !strings.Contains(observed, `"192.0.2.44"`) ||
		strings.Contains(observed, `"192.0.2.4"`) || !strings.Contains(overrides, "Notebook do escritório") {
		t.Fatalf("identity, address or overrides lost during recovery: %v", err)
	}
}

func TestDeviceIdentityMigration(t *testing.T) {
	dir := t.TempDir()
	old, err := sql.Open("sqlite", filepath.Join(dir, "jekitik.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`CREATE TABLE devices(mac TEXT PRIMARY KEY, observed TEXT, last_seen INTEGER, online INTEGER, overrides TEXT);
 INSERT INTO devices VALUES('00:11:22:33:44:55','{}',12345,1,'{"name":"Legado"}');`)
	closeErr := old.Close()
	if err != nil || closeErr != nil {
		t.Fatalf("legacy fixture: %v, %v", err, closeErr)
	}
	var previous string
	for range 2 {
		db, err := openDatabase(dir)
		if err != nil {
			t.Fatal(err)
		}
		var id, overrides string
		var firstSeen int64
		var estimated bool
		err = db.QueryRow(`SELECT i.id,i.first_seen,i.first_seen_estimated,d.overrides FROM device_identity i JOIN devices d USING(mac)`).Scan(&id, &firstSeen, &estimated, &overrides)
		db.Close()
		if err != nil || id == "" || firstSeen != 12345 || !estimated || overrides != `{"name":"Legado"}` || (previous != "" && id != previous) {
			t.Fatalf("legacy identity not preserved: %v", err)
		}
		previous = id
	}
}
