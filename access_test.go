package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAccessPreview(t *testing.T) {
	got := previewAccess([]string{"192.0.2.4", "::ffff:192.0.2.4", "2001:db8::4", "fe80::1", "invalid", "ff02::1"})
	if !reflect.DeepEqual(got.IPv4, []string{"192.0.2.4"}) || !reflect.DeepEqual(got.IPv6, []string{"2001:db8::4"}) {
		t.Fatalf("unexpected addresses: %#v", got)
	}
	now := time.Date(2026, 12, 8, 23, 0, 0, 0, time.UTC)
	tomorrow, err := accessExpiry("block", "tomorrow", nil, now)
	if err != nil || !tomorrow.Equal(time.Date(2026, 12, 9, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected expiry: %v, %v", tomorrow, err)
	}
	if _, err := accessExpiry("block", "custom", &now, now); err == nil {
		t.Fatal("accepted elapsed expiry")
	}
}

func TestAccessDryRunPersistence(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	i := inventory{db: db}
	if err := i.save(t.Context(), map[string]observation{"00:11:22:33:44:55": {Addresses: []string{"192.0.2.4", "2001:db8::4"}}}, true, now); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := db.QueryRow("SELECT id FROM device_identity").Scan(&id); err != nil {
		t.Fatal(err)
	}
	app := application{db: db}
	cookie := httptest.NewRecorder()
	if err := app.issueSession(t.Context(), cookie, "admin", true, make([]byte, 16), make([]byte, 32)); err != nil {
		t.Fatal(err)
	}
	const origin = "http://127.0.0.1:8080"
	handler := app.handler()
	request := func(method, body string, authenticated bool, want int) map[string]any {
		t.Helper()
		r := httptest.NewRequest(method, origin+"/api/devices/"+id+"/access", strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		if authenticated {
			r.AddCookie(cookie.Result().Cookies()[0])
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("status %d: %s", w.Code, w.Body)
		}
		var output map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &output); err != nil {
			t.Fatal(err)
		}
		return output
	}
	request(http.MethodGet, "", false, 401)
	request(http.MethodPost, `{"desired":"block","period":"15m","requestID":"00000000000000000000000000000001"}`, false, 401)
	const block = `{"desired":"block","period":"15m","requestID":"00000000000000000000000000000001"}`
	app.protected = []netip.Prefix{netip.MustParsePrefix("2001:db8::/64")}
	request(http.MethodPost, block, true, 409)
	app.protected = nil
	for range 2 {
		got := request(http.MethodPost, block, true, 200)
		if got["desired"] != "block" || got["applied"] != "not_applied" || len(got["history"].([]any)) != 1 {
			t.Fatalf("unexpected policy: %v", got)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openDatabase(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	app.db = reopened
	if got := request(http.MethodGet, "", true, 200); got["desired"] != "block" {
		t.Fatal("lost persisted policy")
	}
	if _, err := reopened.Exec("UPDATE access_history SET expires=?", now.Add(-time.Minute).Unix()); err != nil {
		t.Fatal(err)
	}
	if got := request(http.MethodGet, "", true, 200); got["desired"] != "default" {
		t.Fatal("expired simulation should revert to default")
	}
	got := request(http.MethodPost, `{"desired":"allow","period":"indefinite","requestID":"00000000000000000000000000000002"}`, true, 200)
	if got["desired"] != "allow" || got["applied"] != "not_applied" || len(got["history"].([]any)) != 2 {
		t.Fatalf("unexpected release: %v", got)
	}
}

func TestSimulatedReconciliation(t *testing.T) {
	now := time.Now()
	p := previewAccess([]string{"192.0.2.1", "2001:db8::1"})
	block := accessPolicy{Desired: "block"}
	history := []accessPolicy{{Desired: "allow"}, block}
	got := simulateExecution(history, p, now)
	if len(got.After.IPv4)+len(got.After.IPv6) != 0 || len(got.Restored.IPv4) != 1 || len(got.Restored.IPv6) != 1 || got.ExistingConnections != "preserved" {
		t.Fatal(got)
	}
	block.Expires = &now
	got = simulateExecution([]accessPolicy{block}, p, now)
	if got.Reason != "expired" || len(got.After.IPv4)+len(got.After.IPv6) != 0 {
		t.Fatal(got)
	}
	p.Protected = true
	block.Expires = nil
	got = simulateExecution([]accessPolicy{block}, p, now)
	if got.Reason != "protected" || len(got.After.IPv4)+len(got.After.IPv6) != 0 {
		t.Fatal(got)
	}
}
