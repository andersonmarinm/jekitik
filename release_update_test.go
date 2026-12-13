package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func releaseFixture(rev int) releaseInfo {
	return releaseInfo{Version: releaseProtocolVersion, Revision: rev, Series: releaseSeries, Channel: updateChannel, Tag: fmt.Sprintf("1.0.0-beta.2-v4.6-r%d", rev), Digest: "sha256:" + strings.Repeat("a", 64), Commit: strings.Repeat("b", 40), Published: time.Now().UTC().Format(time.RFC3339), Notes: []string{"Fixture local"}}
}
func TestReleaseValidationAndCache(t *testing.T) {
	v := releaseFixture(releaseRevision + 1)
	if e := validateRelease(v, updateChannel); e != nil {
		t.Fatal(e)
	}
	for _, change := range []func(*releaseInfo){func(x *releaseInfo) { x.Tag = "latest" }, func(x *releaseInfo) { x.Channel = "unknown" }, func(x *releaseInfo) { x.Digest = "sha256:bad" }, func(x *releaseInfo) { x.Revision = 0 }, func(x *releaseInfo) { x.Published = "invalid" }, func(x *releaseInfo) { x.Notes = []string{strings.Repeat("x", 501)} }} {
		bad := v
		change(&bad)
		if validateRelease(bad, updateChannel) == nil {
			t.Fatal("invalid manifest accepted", bad)
		}
	}
	m := newUpdateManager()
	calls := 0
	m.fetch = func(context.Context, string) (releaseInfo, error) { calls++; return v, nil }
	if s := m.check(context.Background(), false); s.State != "available" {
		t.Fatal(s)
	}
	if s := m.check(context.Background(), true); s.State != "available" || calls != 1 {
		t.Fatal("rate limit", s, calls)
	}
	m.next = time.Time{}
	m.fetch = func(context.Context, string) (releaseInfo, error) {
		return releaseInfo{}, errors.New("fixture offline")
	}
	if s := m.check(context.Background(), false); s.State != "unavailable" || s.Latest != nil {
		t.Fatal("stale release advertised", s)
	}
	m.next = time.Time{}
	m.fetch = func(context.Context, string) (releaseInfo, error) { return releaseFixture(releaseRevision), nil }
	if s := m.check(context.Background(), false); s.State != "current" {
		t.Fatal(s)
	}
	m.next = time.Time{}
	m.fetch = func(context.Context, string) (releaseInfo, error) { return releaseFixture(releaseRevision - 1), nil }
	if s := m.check(context.Background(), false); s.State != "older_channel" {
		t.Fatal(s)
	}
}

type releaseRoundTripper func(*http.Request) (*http.Response, error)

func (f releaseRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestReleaseRegistryMismatch(t *testing.T) {
	index := []byte("{\"manifests\":[{\"platform\":{\"os\":\"linux\",\"architecture\":\"arm64\"}},{\"platform\":{\"os\":\"linux\",\"architecture\":\"amd64\"}}]}")
	h := sha256.Sum256(index)
	v := releaseFixture(releaseRevision + 1)
	v.Digest = "sha256:" + hex.EncodeToString(h[:])
	manifest, _ := json.Marshal(v)
	bad := false
	client := &http.Client{Transport: releaseRoundTripper(func(r *http.Request) (*http.Response, error) {
		var body []byte
		switch {
		case r.URL.String() == channelManifestURL(updateChannel):
			body = manifest
		case r.URL.Path == "/token":
			body = []byte("{\"token\":\"public-fixture\"}")
		case strings.HasSuffix(r.URL.Path, "/manifests/"+v.Tag):
			body = index
		case strings.HasSuffix(r.URL.Path, "/manifests/stable"):
			body = index
			if bad {
				body = []byte("{}")
			}
		default:
			t.Fatal("unexpected destination", r.URL)
			return nil, errors.New("destination")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header)}, nil
	})}
	if _, e := fetchReleaseWithClient(context.Background(), client, updateChannel); e != nil {
		t.Fatal(e)
	}
	bad = true
	if _, e := fetchReleaseWithClient(context.Background(), client, updateChannel); e == nil {
		t.Fatal("channel digest mismatch accepted")
	}
}
func TestReleaseSnapshotAndPrepare(t *testing.T) {
	t.Setenv("JEKITIK_UPDATE_CHANNEL", "stable")
	t.Setenv("JEKITIK_UPDATE_APP_NAME", "jekitik-beta2")
	dir := t.TempDir()
	db, e := openDatabase(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if _, e = db.Exec("INSERT INTO monitored_interfaces(name,enabled) VALUES('fixture',1)"); e != nil {
		t.Fatal(e)
	}
	m := newUpdateManager()
	v := releaseFixture(releaseRevision + 1)
	m.fetch = func(context.Context, string) (releaseInfo, error) { return v, nil }
	a := application{db: db, dataDir: dir, updates: m}
	request := func(confirm bool, rev int, digest string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(map[string]any{"Action": "prepare", "Confirm": confirm, "Revision": rev, "Digest": digest, "Channel": updateChannel})
		w := httptest.NewRecorder()
		a.releaseAPI(w, httptest.NewRequest("POST", "/api/releases", bytes.NewReader(b)))
		return w
	}
	if w := request(false, v.Revision, v.Digest); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if w := request(true, v.Revision, "bad"); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if _, e = os.Stat(filepath.Join(dir, "update-backups", "pre-update.db")); !os.IsNotExist(e) {
		t.Fatal("backup without confirmation", e)
	}
	w := request(true, v.Revision, v.Digest)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var p updatePlan
	if json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Command != "/app/update jekitik-beta2" || p.TargetRevision != v.Revision {
		t.Fatal(w.Body.String())
	}
	path := filepath.Join(dir, p.Backup)
	st, e := os.Stat(path)
	if e != nil || st.Mode().Perm() != 0600 {
		t.Fatal(e)
	}
	snapshot, e := sql.Open("sqlite", path)
	if e != nil {
		t.Fatal(e)
	}
	defer snapshot.Close()
	var count int
	if e = snapshot.QueryRow("SELECT count(*) FROM monitored_interfaces WHERE name='fixture' AND enabled=1").Scan(&count); e != nil || count != 1 {
		t.Fatal(count, e)
	}
	t.Setenv("JEKITIK_UPDATE_APP_NAME", "bad; /system/reboot")
	if w = request(true, v.Revision, v.Digest); w.Code != 200 {
		t.Fatal(w.Code)
	}
	p = updatePlan{}
	if json.Unmarshal(w.Body.Bytes(), &p) != nil || p.Command != "" {
		t.Fatal("unsafe command generated", w.Body.String())
	}
	// Verify auth middleware rejects anonymous GET.
	unauth := httptest.NewRecorder()
	a.admin(a.releaseAPI)(unauth, httptest.NewRequest("GET", "/api/releases", nil))
	if unauth.Code != 401 {
		t.Fatal(unauth.Code)
	}
}

func TestReleaseChannels(t *testing.T) {
	dir := t.TempDir()
	db, e := openDatabase(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	m := newUpdateManager()
	m.fetch = func(_ context.Context, c string) (releaseInfo, error) {
		v := releaseFixture(releaseRevision)
		v.Channel = c
		if c == "beta" {
			v.Revision = releaseRevision + 1
			v.Tag = fmt.Sprintf("1.0.0-beta.2-v4.6-r%d", v.Revision)
		}
		return v, nil
	}
	a := application{db: db, dataDir: dir, updates: m}
	post := func(v map[string]any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(v)
		w := httptest.NewRecorder()
		a.releaseAPI(w, httptest.NewRequest("POST", "/api/releases", bytes.NewReader(b)))
		return w
	}
	if m.check(context.Background(), false).State != "current" {
		t.Fatal("stable not current")
	}
	w := post(map[string]any{"Action": "channel", "Channel": "beta"})
	var st updateStatus
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &st) != nil || st.Channel != "beta" || st.State != "available" {
		t.Fatal(w.Body.String())
	}
	var selected string
	if e = db.QueryRow("SELECT channel FROM release_settings WHERE id=1").Scan(&selected); e != nil || selected != "beta" {
		t.Fatal(selected, e)
	}
	if newUpdateManager(selected).current().Channel != "beta" {
		t.Fatal("not restored")
	}
	w = post(map[string]any{"Action": "prepare", "Confirm": true, "Revision": releaseRevision + 1, "Digest": st.Latest.Digest, "Channel": "stable"})
	if w.Code != 409 {
		t.Fatal("cross-channel plan accepted")
	}
	w = post(map[string]any{"Action": "channel", "Channel": "unknown"})
	if w.Code != 400 {
		t.Fatal("invalid channel accepted")
	}
	w = post(map[string]any{"Action": "channel", "Channel": "stable"})
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &st) != nil || st.Channel != "stable" || st.State != "current" {
		t.Fatal(w.Body.String())
	}
	m.fetch = func(_ context.Context, c string) (releaseInfo, error) {
		v := releaseFixture(releaseRevision - 1)
		v.Channel = c
		return v, nil
	}
	older := releaseFixture(releaseRevision - 1)
	w = post(map[string]any{"Action": "prepare", "Confirm": true, "Revision": older.Revision, "Digest": older.Digest, "Channel": "stable"})
	if w.Code != 409 {
		t.Fatal("downgrade without consent accepted")
	}
	w = post(map[string]any{"Action": "prepare", "Confirm": true, "AllowDowngrade": true, "Revision": older.Revision, "Digest": older.Digest, "Channel": "stable"})
	var plan updatePlan
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &plan) != nil || !plan.Downgrade || plan.Channel != "stable" {
		t.Fatal(w.Body.String())
	}
}

func TestReleaseR17Compatibility(t *testing.T) {
	v := releaseFixture(18)
	if v.Version != "V1.0 Beta2" || v.Tag != "1.0.0-beta.2-v4.6-r18" || validateRelease(v, updateChannel) != nil {
		t.Fatal(v)
	}
	if localUpdateStatus(updateChannel).CurrentVersion != "V1.0 Beta3" {
		t.Fatal("display version")
	}
	v.Version = "V1.0 Beta2.1"
	if validateRelease(v, updateChannel) == nil {
		t.Fatal("incompatible wire version accepted")
	}
}

// The Beta3 image retains the legacy wire contract so a R24 client can
// parse and offer R25, while the R25 binary identifies its commercial tag.
func TestR25LegacyManifestCompatibility(t *testing.T) {
	v := releaseFixture(25)
	v.Channel = "beta"
	if v.Version != "V1.0 Beta2" || v.Tag != "1.0.0-beta.2-v4.6-r25" || validateRelease(v, "beta") != nil {
		t.Fatal(v)
	}
	raw, e := json.Marshal(v)
	if e != nil {
		t.Fatal(e)
	}
	var legacy releaseInfo
	if strictJSON(raw, &legacy) != nil || legacy.Revision <= 24 {
		t.Fatal("R24 contract cannot announce R25")
	}
	if releaseTag != "1.0.0-beta.3-v4.6-r25" || releaseRevision != 25 {
		t.Fatal("commercial identity")
	}
	canonical := v
	canonical.Tag = releaseTag
	if validateRelease(canonical, "beta") == nil {
		t.Fatal("wire tag must remain compatible")
	}
	stable := releaseFixture(19)
	stable.Channel = "stable"
	if validateRelease(stable, "stable") != nil {
		t.Fatal("Stable R19 rejected")
	}
}

func TestR25UpdateTransportDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{context.DeadlineExceeded, "tempo limite da consulta HTTPS de atualização"},
		{&net.DNSError{Err: "private", Name: "private.example"}, "falha na resolução DNS da fonte de atualização"},
		{x509.UnknownAuthorityError{}, "certificado HTTPS da fonte de atualização não confiável ou inválido"},
		{errReleaseRedirect, "redirecionamento recusado"},
		{errors.New("private transport details"), "consulta HTTPS indisponível"},
	} {
		client := &http.Client{Transport: releaseRoundTripper(func(*http.Request) (*http.Response, error) { return nil, tc.err })}
		_, err := updateGet(context.Background(), client, "https://example.invalid", "", 100)
		if err == nil || err.Error() != tc.want {
			t.Fatal(err, tc.want)
		}
	}
}
