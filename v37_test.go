package main

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAuxiliaryRadioRoaming(t *testing.T) {
	now := time.Now()
	mac := "02:00:00:00:00:01"
	observed := map[string]observation{mac: {Interfaces: []string{"primary"}, VLANs: []string{"12"}}}
	wireless := []map[string]string{{"mac-address": "02-00-00-00-00-01", "interface": "radio-a", "ssid": "A", "vlan-id": "12"}, {"mac-address": "02:00:00:00:00:02", "interface": "radio-b", "ssid": "outside"}}
	counts := enrichWiFi(observed, [][]map[string]string{wireless}, now)
	if counts.Enriched != 1 || counts.Outside != 1 || len(observed) != 1 || observed[mac].WiFi.SSID != "A" {
		t.Fatal(counts)
	}
	wireless[0]["interface"] = "radio-b"
	wireless[0]["ssid"] = "B"
	observed[mac] = observation{Interfaces: []string{"primary"}, VLANs: []string{"12"}}
	counts = enrichWiFi(observed, [][]map[string]string{wireless}, now)
	if observed[mac].WiFi.Radio != "radio-b" || len(observed[mac].SSIDs) != 1 {
		t.Fatal(counts)
	}
	wireless[0]["vlan-id"] = "13"
	counts = enrichWiFi(observed, [][]map[string]string{wireless}, now)
	if counts.Enriched != 0 {
		t.Fatal("cross-vlan enrichment")
	}
}
func TestManagedTLSModes(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("unprivileged fixture required")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	cert, key, err := managedTLS(dir, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = managedTLS(dir, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	next, _ := os.ReadFile(cert)
	if string(next) != string(bytes) {
		t.Fatal("unexpected rotation")
	}
	os.Chmod(key, 0644)
	if _, _, err = managedTLS(dir, "localhost"); err == nil {
		t.Fatal("permissive key accepted")
	}
	if _, err = os.Stat(filepath.Join(dir, "tls-identity")); err != nil {
		t.Fatal(err)
	}
}

type labLists struct{ entries []netip.Addr }

func (l *labLists) Addresses(context.Context, string) ([]netip.Addr, error) {
	return append([]netip.Addr{}, l.entries...), nil
}
func (l *labLists) Set(_ context.Context, _ string, a netip.Addr, present bool) error {
	if present {
		l.entries = append(l.entries, a)
	} else {
		l.entries = nil
	}
	return nil
}
func TestAuditedBenchRetry(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(dir)
	if err != nil {
		t.Fatal(err)
	}
	ip := netip.MustParseAddr("192.0.2.2")
	want := []netip.Addr{ip}
	e := BenchExecutor{DB: db, Lists: &labLists{}, Protected: []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}, Identity: func(context.Context, string) ([]netip.Addr, error) { return want, nil }}
	if err = e.Execute(t.Context(), "operator", "device", "one", want); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = openDatabase(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	e.DB = db
	if err = e.Execute(t.Context(), "operator", "device", "one", want); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = db.QueryRow("SELECT COUNT(*) FROM bench_events").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestSyncRetention(t *testing.T) {
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for range 125 {
		if _, err = db.Exec("INSERT INTO sync_runs(report) VALUES('{}')"); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if db.QueryRow("SELECT COUNT(*) FROM sync_runs").Scan(&n) != nil || n != 120 {
		t.Fatal(n)
	}
}

func TestInterruptedOwnerExcludesConflictAndRecovers(t *testing.T) {
	db, err := openDatabase(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := netip.MustParseAddr("192.0.2.4")
	l := &labLists{[]netip.Addr{a}}
	e := BenchExecutor{DB: db, Lists: l, Protected: []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}, Identity: func(context.Context, string) ([]netip.Addr, error) { return []netip.Addr{a}, nil }}
	_, err = db.Exec("INSERT INTO bench_operations(device,id,actor,target,prior,state) VALUES('d','old','admin','[]','[]','running')")
	if err != nil {
		t.Fatal(err)
	}
	if e.Execute(t.Context(), "admin", "d", "other", nil) == nil {
		t.Fatal("accepted concurrent execution")
	}
	if err = e.RecoverInterrupted(t.Context()); err != nil || len(l.entries) != 0 {
		t.Fatal(err, l.entries)
	}
	if err = e.Execute(t.Context(), "admin", "d", "other", nil); err != nil {
		t.Fatal(err)
	}
}
