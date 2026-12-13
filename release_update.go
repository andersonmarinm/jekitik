package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const productVersion = "V1.0 Beta3"

// R17–R24 clients enforce this exact wire version and tag family. R25 retains a
// Beta3 commercial tag plus a legacy immutable alias. Do not add fields to
// the channel manifest: older strictJSON clients reject unknown fields.
const releaseProtocolVersion = "V1.0 Beta2"
const releaseRevision = 25
const releaseSeries = "4.6"
const updateChannel = "stable"
const updateRepo = "andersonmarinm/jekitik"
const updateRegistry = "ghcr.io/" + updateRepo

func channelManifestURL(channel string) string {
	return "https://raw.githubusercontent.com/" + updateRepo + "/main/deploy/updates/" + channel + ".json"
}
func validChannel(channel string) bool { return channel == "stable" || channel == "beta" }

const releaseTag = "1.0.0-beta.3-v4.6-r25"
const updateCheckTTL = 6 * time.Hour

var releaseHash = regexp.MustCompile("^[a-f0-9]{40}$")
var releaseDigest = regexp.MustCompile("^sha256:[a-f0-9]{64}$")
var safeAppName = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")

type releaseInfo struct {
	Version   string
	Revision  int
	Series    string
	Channel   string
	Tag       string
	Digest    string
	Commit    string
	Published string
	Notes     []string
}
type updateStatus struct {
	CurrentVersion    string
	CurrentRevision   int
	CurrentTag        string
	Channel           string
	AppNameConfigured bool
	AppName           string
	State             string
	CheckedAt         int64
	Latest            *releaseInfo
	Error             string
}
type updatePlan struct {
	TargetRevision int
	TargetTag      string
	Digest         string
	Backup         string
	BackupSHA256   string
	PreparedAt     int64
	Command        string
	Channel        string
	Image          string
	Downgrade      bool
}
type updateManager struct {
	mu        sync.Mutex
	checkMu   sync.Mutex
	prepareMu sync.Mutex
	status    updateStatus
	next      time.Time
	fetch     func(context.Context, string) (releaseInfo, error)
}

func newUpdateManager(channel ...string) *updateManager {
	c := updateChannel
	if len(channel) > 0 && validChannel(channel[0]) {
		c = channel[0]
	}
	return &updateManager{status: localUpdateStatus(c), fetch: fetchRelease}
}
func localUpdateStatus(selected string) updateStatus {
	name := os.Getenv("JEKITIK_UPDATE_APP_NAME")
	channel := safeAppName.MatchString(name)
	if !channel {
		name = ""
	}
	return updateStatus{CurrentVersion: productVersion, CurrentRevision: releaseRevision, CurrentTag: releaseTag, Channel: selected, AppNameConfigured: channel, AppName: name, State: "unchecked"}
}
func validateRelease(v releaseInfo, channel string) error {
	if v.Version != releaseProtocolVersion || !validChannel(channel) || v.Channel != channel || v.Series != releaseSeries || v.Revision < 1 || v.Revision > 999999 || v.Tag != fmt.Sprintf("1.0.0-beta.2-v4.6-r%d", v.Revision) || !releaseHash.MatchString(v.Commit) || !releaseDigest.MatchString(v.Digest) {
		return errors.New("manifesto de versão inválido")
	}
	t, e := time.Parse(time.RFC3339, v.Published)
	if e != nil || t.After(time.Now().Add(24*time.Hour)) {
		return errors.New("data da publicação inválida")
	}
	if len(v.Notes) > 20 {
		return errors.New("notas de versão acima do limite")
	}
	for _, s := range v.Notes {
		if len(s) > 500 {
			return errors.New("nota de versão acima do limite")
		}
	}
	return nil
}

var errReleaseRedirect = errors.New("redirecionamento recusado")

// Only expose stable, actionable categories; transport errors may contain
// local network details, credentials or URLs and must not reach the portal.
func releaseTransportError(err error) error {
	var dnsErr *net.DNSError
	var certErr *tls.CertificateVerificationError
	var unknown x509.UnknownAuthorityError
	var hostname x509.HostnameError
	var invalid x509.CertificateInvalidError
	var netErr net.Error
	switch {
	case errors.Is(err, errReleaseRedirect):
		return errReleaseRedirect
	case errors.As(err, &certErr) || errors.As(err, &unknown) || errors.As(err, &hostname) || errors.As(err, &invalid):
		return errors.New("certificado HTTPS da fonte de atualização não confiável ou inválido")
	case errors.As(err, &dnsErr):
		return errors.New("falha na resolução DNS da fonte de atualização")
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()):
		return errors.New("tempo limite da consulta HTTPS de atualização")
	default:
		return errors.New("consulta HTTPS indisponível")
	}
}
func updateGet(ctx context.Context, client *http.Client, endpoint, token string, limit int64) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if e != nil {
		return nil, e
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json")
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, releaseTransportError(e)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fonte de atualização respondeu HTTP %d", res.StatusCode)
	}
	if res.ContentLength > limit {
		return nil, errors.New("resposta acima do limite")
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if e != nil || int64(len(b)) > limit {
		return nil, errors.New("resposta incompleta ou acima do limite")
	}
	return b, nil
}
func strictJSON(b []byte, v any) error {
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		return errors.New("JSON inválido")
	}
	return nil
}
func fetchRelease(ctx context.Context, channel string) (releaseInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 9*time.Second)
	defer cancel()
	// All destinations are compile-time public HTTPS URLs. No user-provided URL, proxy, or redirect.
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.DisableCompression = true
	tr.MaxResponseHeaderBytes = 32768
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errReleaseRedirect }}
	return fetchReleaseWithClient(ctx, client, channel)
}
func fetchReleaseWithClient(ctx context.Context, client *http.Client, channel string) (releaseInfo, error) {
	var v releaseInfo
	if !validChannel(channel) {
		return v, errors.New("canal inválido")
	}
	b, e := updateGet(ctx, client, channelManifestURL(channel), "", 16384)
	if e != nil {
		return v, e
	}
	if e = strictJSON(b, &v); e != nil {
		return v, e
	}
	if e = validateRelease(v, channel); e != nil {
		return v, e
	}
	b, e = updateGet(ctx, client, "https://ghcr.io/token?service=ghcr.io&scope=repository:"+updateRepo+":pull", "", 16384)
	if e != nil {
		return v, e
	}
	var auth struct{ Token string }
	if e = json.Unmarshal(b, &auth); e != nil || auth.Token == "" || len(auth.Token) > 8192 {
		return v, errors.New("token público GHCR inválido")
	}
	// Confirm BOTH immutable release and moving channel point to the announced digest.
	for _, tag := range []string{v.Tag, channel} {
		b, e = updateGet(ctx, client, "https://ghcr.io/v2/"+updateRepo+"/manifests/"+tag, auth.Token, 1<<20)
		if e != nil {
			return v, e
		}
		hash := sha256.Sum256(b)
		if "sha256:"+hex.EncodeToString(hash[:]) != v.Digest {
			return v, errors.New("manifesto e canal OCI divergentes")
		}
		var idx struct {
			Manifests []struct {
				Platform struct{ OS, Architecture string }
			}
		}
		if json.Unmarshal(b, &idx) != nil {
			return v, errors.New("índice OCI inválido")
		}
		arch := map[string]bool{}
		for _, m := range idx.Manifests {
			if m.Platform.OS == "linux" {
				arch[m.Platform.Architecture] = true
			}
		}
		if !arch["amd64"] || !arch["arm64"] {
			return v, errors.New("arquiteturas OCI incompletas")
		}
	}
	return v, nil
}
func (m *updateManager) current() updateStatus { m.mu.Lock(); defer m.mu.Unlock(); return m.status }
func (m *updateManager) check(ctx context.Context, force bool) updateStatus {
	m.checkMu.Lock()
	defer m.checkMu.Unlock()
	m.mu.Lock()
	due := time.Now().After(m.next)
	last := m.status.CheckedAt
	channel := m.status.Channel
	m.mu.Unlock()
	// Manual recheck is rate-limited to 30s, except initial check.
	if !due && (!force || time.Now().Unix()-last < 30) {
		return m.current()
	}
	v, e := m.fetch(ctx, channel)
	if e == nil {
		e = validateRelease(v, channel)
	}
	s := localUpdateStatus(channel)
	s.CheckedAt = time.Now().Unix()
	ttl := updateCheckTTL
	if e != nil {
		s.State = "unavailable"
		s.Error = e.Error()
		ttl = 5 * time.Minute
	} else {
		s.Latest = &v
		switch {
		case v.Revision > releaseRevision:
			s.State = "available"
		case v.Revision == releaseRevision:
			s.State = "current"
		default:
			s.State = "older_channel"
		}
	}
	m.mu.Lock()
	m.status = s
	m.next = time.Now().Add(ttl)
	m.mu.Unlock()
	return s
}
func makeUpdateSnapshot(ctx context.Context, db *sql.DB, dataDir string) (string, string, error) {
	dir := filepath.Join(dataDir, "update-backups")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", "", e
	}
	// One rotating snapshot, created atomically; never remove the last valid copy on failure.
	f, e := os.CreateTemp(dir, "snapshot-*.db")
	if e != nil {
		return "", "", e
	}
	name := f.Name()
	f.Close()
	if e = os.Remove(name); e != nil {
		return "", "", e
	}
	defer os.Remove(name)
	if _, e = db.ExecContext(ctx, "VACUUM INTO ?", name); e != nil {
		return "", "", e
	}
	if e = os.Chmod(name, 0600); e != nil {
		return "", "", e
	}
	file, e := os.Open(name)
	if e != nil {
		return "", "", e
	}
	hash := sha256.New()
	_, e = io.Copy(hash, file)
	file.Close()
	if e != nil {
		return "", "", e
	}
	// Check the independent SQLite file, including WAL-backed data copied by VACUUM INTO.
	copyDB, e := sql.Open("sqlite", name+"?mode=ro")
	if e != nil {
		return "", "", e
	}
	var result string
	e = copyDB.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&result)
	copyDB.Close()
	if e != nil || result != "ok" {
		return "", "", errors.New("backup SQLite não passou na verificação")
	}
	dest := filepath.Join(dir, "pre-update.db")
	if e = os.Rename(name, dest); e != nil {
		return "", "", e
	}
	return "update-backups/pre-update.db", hex.EncodeToString(hash.Sum(nil)), nil
}
func (a *application) releaseAPI(w http.ResponseWriter, r *http.Request) {
	m := a.updates
	if m == nil {
		respond(w, 503, map[string]string{"error": "Central de atualização indisponível."})
		return
	}
	if r.Method == "GET" {
		respond(w, 200, m.check(r.Context(), false))
		return
	}
	var in struct {
		Action         string
		Confirm        bool
		Revision       int
		Digest         string
		Channel        string
		AllowDowngrade bool
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]string{"error": "Solicitação inválida."})
		return
	}
	switch in.Action {
	case "channel":
		if !validChannel(in.Channel) {
			respond(w, 400, map[string]string{"error": "Canal inválido."})
			return
		}
		// Serialize with checks/preparation so a stale response cannot replace the selected channel.
		if !m.prepareMu.TryLock() {
			respond(w, 409, map[string]string{"error": "Preparação em andamento."})
			return
		}
		defer m.prepareMu.Unlock()
		m.checkMu.Lock()
		if _, e := a.db.ExecContext(r.Context(), "INSERT INTO release_settings(id,channel) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET channel=excluded.channel", in.Channel); e != nil {
			m.checkMu.Unlock()
			respond(w, 500, map[string]string{"error": "Não foi possível salvar o canal."})
			return
		}
		m.mu.Lock()
		m.status = localUpdateStatus(in.Channel)
		m.next = time.Time{}
		m.mu.Unlock()
		m.checkMu.Unlock()
		respond(w, 200, m.check(r.Context(), false))
	case "check":
		respond(w, 200, m.check(r.Context(), true))
	case "prepare":
		if !in.Confirm {
			respond(w, 400, map[string]string{"error": "Confirme a preparação e a possível indisponibilidade do DNS."})
			return
		}
		if !m.prepareMu.TryLock() {
			respond(w, 409, map[string]string{"error": "Já existe uma preparação em andamento."})
			return
		}
		defer m.prepareMu.Unlock()
		// Revalidate fresh metadata and registry immediately, without using a stale cache.
		ctx, cancel := context.WithTimeout(r.Context(), 13*time.Second)
		defer cancel()
		channel := m.current().Channel
		v, e := m.fetch(ctx, channel)
		if e == nil {
			e = validateRelease(v, channel)
		}
		local := localUpdateStatus(channel)
		if e != nil || v.Revision == releaseRevision || (v.Revision < releaseRevision && !in.AllowDowngrade) || in.Channel != channel || v.Revision != in.Revision || v.Digest != in.Digest {
			respond(w, 409, map[string]string{"error": "Atualização não confirmada, canal alterado ou retorno de versão não autorizado. Verifique novamente."})
			return
		}
		backup, digest, e := makeUpdateSnapshot(ctx, a.db, a.dataDir)
		if e != nil {
			respond(w, 500, map[string]string{"error": "Não foi possível criar e verificar o backup SQLite. Não atualize."})
			return
		}
		command := ""
		if local.AppNameConfigured {
			command = "/app/update " + local.AppName
		}
		respond(w, 200, updatePlan{TargetRevision: v.Revision, TargetTag: v.Tag, Digest: v.Digest, Backup: backup, BackupSHA256: digest, PreparedAt: time.Now().Unix(), Command: command, Channel: channel, Image: updateRegistry + ":" + v.Tag, Downgrade: v.Revision < releaseRevision})
	default:
		respond(w, 400, map[string]string{"error": "Ação inválida."})
	}
}
