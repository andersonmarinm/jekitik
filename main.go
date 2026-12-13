package main

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"jekitik/internal/ui"
	_ "modernc.org/sqlite"
)

const cookieName = "jekitik_session"

type application struct {
	updates           *updateManager
	wan               *wanCollector
	resolver          *dnsResolver
	routerMu          sync.RWMutex
	activationPending bool
	dataDir           string
	pollContext       context.Context
	certificate       *x509.Certificate
	auditDays         int
	db                *sql.DB
	router            *router
	secure            bool
	bootstrap         string
	attempts          chan struct{}
	inventory         *inventory
	protected         []netip.Prefix
}

func main() {
	if len(os.Args) == 3 && os.Args[1] == "tls-metadata" {
		if err := tlsMetadata(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir := config("JEKITIK_DATA", "data")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	db, err := openDatabase(dir)
	if err != nil {
		return err
	}
	defer db.Close()
	router, err := configuredRouter()
	if err != nil {
		return err
	}
	if router == nil {
		stored, err := readOnboarding(dir, "router-connection.json")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return errors.New("configuração de conexão local inválida")
		}
		if err == nil {
			router, err = onboardingRouter(stored)
			if err != nil {
				return errors.New("configuração de conexão local inválida")
			}
			if err = migrateLegacyConfig(dir, stored); err != nil {
				return errors.New("não foi possível proteger configuração local")
			}
		}
	}
	addr := config("JEKITIK_LISTEN", "127.0.0.1:443")
	cert, key := os.Getenv("JEKITIK_TLS_CERT"), os.Getenv("JEKITIK_TLS_KEY")
	if host := os.Getenv("JEKITIK_TLS_HOST"); host != "" {
		if cert != "" || key != "" {
			return errors.New("selecione uma única origem TLS")
		}
		cert, key, err = managedTLS(dir, host)
		if err != nil {
			return err
		}
	}
	if (cert == "") != (key == "") {
		return errors.New("configure o certificado e a chave TLS juntos")
	}
	if cert == "" {
		host, _, err := net.SplitHostPort(addr)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			return errors.New("TLS é obrigatório fora da interface de loopback")
		}
	}
	bootstrap, err := configuredSecret("JEKITIK_SETUP_TOKEN")
	if err != nil {
		return err
	}
	app := &application{dataDir: dir, db: db, router: router, secure: cert != "", bootstrap: bootstrap, attempts: make(chan struct{}, 1)}
	app.auditDays, err = strconv.Atoi(config("JEKITIK_AUDIT_DAYS", "90"))
	if err != nil || app.auditDays < 1 || app.auditDays > 3650 {
		return errors.New("retenção de auditoria inválida")
	}
	app.protected, err = protectedPrefixes(os.Getenv("JEKITIK_PROTECTED_CIDRS"))
	if err != nil {
		return err
	}
	app.inventory, err = configuredInventory(db, router)
	if err != nil {
		return err
	}
	if err = initInventorySetup(db, app.inventory); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	app.pollContext = ctx
	var channel string
	_ = db.QueryRow("SELECT channel FROM release_settings WHERE id=1").Scan(&channel)
	if !validChannel(channel) {
		channel = os.Getenv("JEKITIK_UPDATE_CHANNEL")
	}
	app.updates = newUpdateManager(channel)
	if _, err = db.Exec("INSERT OR IGNORE INTO release_settings(id,channel) VALUES(1,?)", app.updates.current().Channel); err != nil {
		return err
	}
	app.resolver = newDNSResolver(db, configuredDNSBind(), config("JEKITIK_DNS_PORT", "53"), config("JEKITIK_NOTICE_PORT", "80"))
	defer app.resolver.close()
	if err := app.resolver.load(ctx); err != nil {
		log.Print("Servidor DNS não iniciado: revise a configuração e portas no portal.")
	}
	go app.resolver.eventWorker(ctx)
	go app.resolver.listWorker(ctx)
	app.wan = newWAN(db)
	go app.wan.poll(ctx, app)
	if router != nil {
		go app.inventory.poll(ctx)
	}
	srv := &http.Server{Addr: addr, Handler: app.handler(), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Jekitik %s R%d em %s", productVersion, releaseRevision, addr)
	if app.secure {
		pair, err := tls.LoadX509KeyPair(cert, key)
		if err != nil {
			return err
		}
		app.certificate, err = x509.ParseCertificate(pair.Certificate[0])
		if err != nil {
			return err
		}
		srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}}
		listener, err := dnsListen("tcp", addr)
		if err != nil {
			return fmt.Errorf("portal HTTPS %s: %w; configure JEKITIK_LISTEN explicitamente se a porta estiver ocupada", addr, err)
		}
		defer listener.Close()
		return srv.ServeTLS(listener, "", "")
	}
	listener, err := dnsListen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	return srv.Serve(listener)
}

func openDatabase(dir string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath.Join(dir, "jekitik.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA journal_mode=WAL;
 PRAGMA foreign_keys=ON;
 CREATE TABLE IF NOT EXISTS release_settings(id INTEGER PRIMARY KEY CHECK(id=1),channel TEXT NOT NULL CHECK(channel IN ('stable','beta')));
 CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY CHECK(id=1), username TEXT NOT NULL UNIQUE,
  salt BLOB NOT NULL, password_hash BLOB NOT NULL
 );
 CREATE TABLE IF NOT EXISTS user_language (user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, language TEXT NOT NULL CHECK(language IN ('pt-BR','en','es','auto')));
 CREATE TABLE IF NOT EXISTS sessions (
  token_hash BLOB PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id),
  expires_at INTEGER NOT NULL
 );
 CREATE TABLE IF NOT EXISTS devices (
  mac TEXT PRIMARY KEY, observed TEXT NOT NULL, last_seen INTEGER NOT NULL,
  online INTEGER NOT NULL DEFAULT 0, overrides TEXT NOT NULL DEFAULT '{}'

 );
 CREATE TABLE IF NOT EXISTS device_identity (
  mac TEXT PRIMARY KEY REFERENCES devices(mac) ON DELETE CASCADE,
  id TEXT NOT NULL UNIQUE DEFAULT (lower(hex(randomblob(16)))),
  first_seen INTEGER NOT NULL,
  first_seen_estimated INTEGER NOT NULL DEFAULT 0
 );
 INSERT OR IGNORE INTO device_identity(mac,first_seen,first_seen_estimated)
 SELECT mac,last_seen,1 FROM devices;
 CREATE TABLE IF NOT EXISTS schedule_revisions(revision INTEGER PRIMARY KEY,document BLOB NOT NULL,created INTEGER NOT NULL DEFAULT(unixepoch()));
 CREATE TRIGGER IF NOT EXISTS schedule_retention AFTER INSERT ON schedule_revisions BEGIN DELETE FROM schedule_revisions WHERE revision<=NEW.revision-100; END;
 CREATE TABLE IF NOT EXISTS protections(kind TEXT,value TEXT,PRIMARY KEY(kind,value));
 CREATE TABLE IF NOT EXISTS bench_operations(device TEXT,id TEXT,actor TEXT,target TEXT,state TEXT,prior TEXT,applied TEXT,attempts INTEGER NOT NULL DEFAULT 1,created INTEGER DEFAULT(unixepoch()),PRIMARY KEY(device,id));
 CREATE UNIQUE INDEX IF NOT EXISTS bench_owner_lock ON bench_operations(device) WHERE state IN ('running','review');
 CREATE TABLE IF NOT EXISTS bench_events(device TEXT,id TEXT,address TEXT,present INTEGER,rollback INTEGER,result TEXT,created INTEGER DEFAULT(unixepoch()),FOREIGN KEY(device,id) REFERENCES bench_operations(device,id) ON DELETE CASCADE);
 CREATE TABLE IF NOT EXISTS policy_audit(device TEXT,operation TEXT,actor TEXT,created INTEGER,prior TEXT,desired TEXT,applied TEXT,objects TEXT,result TEXT,attempt INTEGER,PRIMARY KEY(device,operation));
 CREATE INDEX IF NOT EXISTS audit_created ON policy_audit(created);
 CREATE TABLE IF NOT EXISTS sync_runs (id INTEGER PRIMARY KEY, report TEXT NOT NULL);
 CREATE TRIGGER IF NOT EXISTS sync_retention AFTER INSERT ON sync_runs BEGIN DELETE FROM sync_runs WHERE id <= NEW.id-120; END;
 CREATE TABLE IF NOT EXISTS inventory_setup(id INTEGER PRIMARY KEY CHECK(id=1),completed INTEGER NOT NULL CHECK(completed IN (0,1)),started_at INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS monitored_interfaces (name TEXT PRIMARY KEY, enabled INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS dns_service_audit(id INTEGER PRIMARY KEY, at INTEGER NOT NULL, actor TEXT NOT NULL, prior TEXT NOT NULL, desired TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS dns_service_desired(id INTEGER PRIMARY KEY CHECK(id=1), document TEXT NOT NULL, attempt_at INTEGER NOT NULL, error TEXT NOT NULL, code TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS dns_service_config(id INTEGER PRIMARY KEY CHECK(id=1), document TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS wan_settings(id INTEGER PRIMARY KEY CHECK(id=1), document TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS wan_usage(source TEXT NOT NULL,name TEXT NOT NULL,bucket INTEGER NOT NULL,rx INTEGER NOT NULL,tx INTEGER NOT NULL,seconds REAL NOT NULL,PRIMARY KEY(source,name,bucket));
 CREATE INDEX IF NOT EXISTS wan_usage_bucket ON wan_usage(bucket);
 CREATE TABLE IF NOT EXISTS dns_external_lists(id INTEGER PRIMARY KEY,meta TEXT NOT NULL,content TEXT NOT NULL,backup TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS dns_query_events(id INTEGER PRIMARY KEY, at INTEGER NOT NULL, client TEXT NOT NULL, domain TEXT NOT NULL, app TEXT NOT NULL, category TEXT NOT NULL, qtype TEXT NOT NULL, decision TEXT NOT NULL, policy TEXT NOT NULL, rcode INTEGER NOT NULL, latency INTEGER NOT NULL, cached INTEGER NOT NULL);
 CREATE INDEX IF NOT EXISTS dns_query_at ON dns_query_events(at);
 CREATE TABLE IF NOT EXISTS dns_snapshots (id INTEGER PRIMARY KEY, observed INTEGER NOT NULL, domains TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS dns_rules (kind TEXT NOT NULL, target TEXT NOT NULL, decision TEXT NOT NULL CHECK(decision IN ('allow','block')), PRIMARY KEY(kind,target));
 CREATE TABLE IF NOT EXISTS dns_audit (id INTEGER PRIMARY KEY, created INTEGER NOT NULL, actor TEXT NOT NULL, action TEXT NOT NULL, kind TEXT NOT NULL, target TEXT NOT NULL, prior TEXT NOT NULL, desired TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS access_history (
  id TEXT NOT NULL, device_id TEXT NOT NULL REFERENCES device_identity(id),
  desired TEXT NOT NULL CHECK(desired IN ('allow','block','default')),
  created INTEGER NOT NULL, expires INTEGER, actor TEXT NOT NULL,
  PRIMARY KEY(device_id,id)
 );`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Mounted files keep secret values out of router configuration change logs.
func configuredSecret(key string) (string, error) {
	value, path := os.Getenv(key), os.Getenv(key+"_FILE")
	if path == "" {
		return value, nil
	}
	if value != "" {
		return "", fmt.Errorf("configure apenas uma origem para %s", key)
	}
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("arquivo de %s indisponível", key)
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil || len(raw) > 4096 {
		return "", fmt.Errorf("arquivo de %s inválido", key)
	}
	value = strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	if value == "" || strings.ContainsAny(value, "\r\n\x00") {
		return "", fmt.Errorf("conteúdo de %s inválido", key)
	}
	return value, nil
}

func config(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func (a *application) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/session", a.session)
	mux.HandleFunc("POST /api/preferences/language", a.admin(a.languagePreference))
	mux.HandleFunc("GET /api/releases", a.admin(a.releaseAPI))
	mux.HandleFunc("POST /api/releases", a.admin(a.releaseAPI))
	mux.HandleFunc("POST /api/setup", a.credentials(true))
	mux.HandleFunc("POST /api/login", a.credentials(false))
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/router", a.routerStatus)
	mux.HandleFunc("GET /api/onboarding/defaults", a.admin(a.onboardingDefaults))
	mux.HandleFunc("GET /api/onboarding/services", a.admin(a.discoverServices))
	mux.HandleFunc("POST /api/onboarding/rollback", a.admin(a.rollbackOnboarding))
	mux.HandleFunc("POST /api/onboarding/reset", a.admin(a.resetOnboarding))
	mux.HandleFunc("POST /api/onboarding/generate", a.admin(a.generateOnboarding))
	mux.HandleFunc("POST /api/onboarding/connect", a.admin(a.connectOnboarding))
	mux.HandleFunc("GET /api/dns/deployment", a.admin(a.dnsDeployment))
	mux.HandleFunc("POST /api/dns/deployment", a.admin(a.dnsDeployment))
	mux.HandleFunc("GET /api/dns/service", a.admin(a.dnsService))
	mux.HandleFunc("POST /api/dns/service", a.admin(a.dnsService))
	mux.HandleFunc("POST /api/dns/diagnostics", a.admin(a.dnsDiagnostics))
	mux.HandleFunc("GET /api/wan", a.admin(a.wanAPI))
	mux.HandleFunc("POST /api/wan", a.admin(a.wanAPI))
	mux.HandleFunc("GET /api/dns/telemetry", a.admin(a.dnsTelemetryAPI))
	mux.HandleFunc("POST /api/dns/telemetry", a.admin(a.dnsTelemetryAPI))
	mux.HandleFunc("GET /api/dns/lists", a.admin(a.dnsLists))
	mux.HandleFunc("POST /api/dns/lists", a.admin(a.dnsLists))
	mux.HandleFunc("GET /api/dns/dashboard", a.admin(a.dnsDashboard))
	mux.HandleFunc("GET /api/dns/events", a.admin(a.dnsEvents))
	mux.HandleFunc("GET /api/dns/log", a.admin(a.dnsLog))
	mux.HandleFunc("POST /api/dns/events", a.admin(a.dnsEvents))
	mux.HandleFunc("GET /api/dns", a.admin(a.dnsOverview))
	mux.HandleFunc("POST /api/dns/collect", a.admin(a.dnsCollect))
	mux.HandleFunc("POST /api/dns/rules", a.admin(a.dnsRuleChange))
	mux.HandleFunc("POST /api/dns/simulate", a.admin(a.dnsSimulate))
	mux.HandleFunc("POST /api/dns/test-policy", a.admin(a.dnsPolicyTest))
	mux.HandleFunc("POST /api/dns/clear", a.admin(a.dnsClear))
	mux.HandleFunc("GET /api/schedules", a.admin(a.schedules))
	mux.HandleFunc("POST /api/schedules", a.admin(a.schedules))
	mux.HandleFunc("GET /api/protections", a.admin(a.protectionSettings))
	mux.HandleFunc("POST /api/protections", a.admin(a.protectionSettings))
	mux.HandleFunc("GET /api/certificate", a.admin(a.certificateStatus))
	mux.HandleFunc("GET /api/sync", a.admin(a.syncStatus))
	mux.HandleFunc("GET /api/inventory/setup", a.admin(a.inventorySetupAPI))
	mux.HandleFunc("POST /api/inventory/setup", a.admin(a.inventorySetupAPI))
	mux.HandleFunc("GET /api/interfaces", a.admin(a.interfaces))
	mux.HandleFunc("POST /api/interfaces", a.admin(a.interfaces))
	mux.HandleFunc("GET /api/devices", a.admin(a.listDevices))
	mux.HandleFunc("POST /api/devices/{key}", a.admin(a.updateDevice))
	mux.HandleFunc("GET /api/devices/{id}/access", a.admin(a.access))
	mux.HandleFunc("POST /api/devices/{id}/access", a.admin(a.access))
	assets := ui.Files()
	mux.Handle("GET /", http.FileServerFS(assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.secure {
			host, _, err := net.SplitHostPort(r.Host)
			if err != nil || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
				http.Error(w, "Host inválido.", http.StatusBadRequest)
				return
			}
		}
		// Public notice is isolated from the authenticated portal. The explicit
		// route works on the legitimate portal origin; a blocked foreign Host
		// that reaches HTTPS must never fall through to the administrative SPA.
		if a.resolver != nil {
			host := r.Host
			if h, _, err := net.SplitHostPort(host); err == nil {
				host = h
			}
			foreignBlocked := a.secure && a.certificate != nil && a.certificate.VerifyHostname(host) != nil && a.resolver.blockedNoticeHost(r)
			if r.URL.Path == "/blocked" || r.URL.Path == "/jekitik-logo.png" || foreignBlocked {
				a.resolver.blockPage(w, r)
				return
			}
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.URL.Path == "/" || r.URL.Path == "/sw.js" {
			w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method == http.MethodPost {
				origin, err := url.Parse(r.Header.Get("Origin"))
				scheme := "http"
				if a.secure {
					scheme = "https"
				}
				if err != nil || origin.Scheme != scheme || !strings.EqualFold(origin.Host, r.Host) || r.Header.Get("Content-Type") != "application/json" {
					respond(w, 403, map[string]string{"error": "Origem da solicitação inválida."})
					return
				}
			}
		} else if r.URL.Path == "/" {
			if _, err := fs.Stat(assets, "index.html"); err != nil {
				http.Error(w, "Compile a interface com npm --prefix web run build.", 503)
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/api/onboarding/") {
			a.routerMu.Lock()
			defer a.routerMu.Unlock()
		} else if strings.HasPrefix(r.URL.Path, "/api/") {
			a.routerMu.RLock()
			defer a.routerMu.RUnlock()
		}
		mux.ServeHTTP(w, r)
	})
}

func respond(w http.ResponseWriter, code int, data any) {
	if code >= 400 {
		data = addAPIErrorCode(data)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

func (a *application) username(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	digest := sha256.Sum256([]byte(cookie.Value))
	var name string
	_ = a.db.QueryRowContext(r.Context(), `SELECT username FROM users JOIN sessions ON users.id=sessions.user_id
 WHERE token_hash=? AND expires_at>?`, digest[:], time.Now().Unix()).Scan(&name)
	return name
}

func (a *application) session(w http.ResponseWriter, r *http.Request) {
	var count int
	if err := a.db.QueryRowContext(r.Context(), "SELECT count(*) FROM users").Scan(&count); err != nil {
		respond(w, 500, map[string]string{"error": "Banco indisponível."})
		return
	}
	username := a.username(r)
	var language string
	if username != "" {
		_ = a.db.QueryRowContext(r.Context(), "SELECT language FROM user_language JOIN users ON users.id=user_language.user_id WHERE username=?", username).Scan(&language)
	}
	respond(w, 200, map[string]any{"language": language, "username": username, "inventorySetupRequired": username != "" && a.inventorySetupRequired(), "setup": count == 0, "setupEnabled": len(a.bootstrap) >= 24, "routerConfigured": a.router != nil, "onboardingRequired": a.secure && a.router == nil})
}

func (a *application) credentials(setup bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case a.attempts <- struct{}{}:
			defer func() { <-a.attempts }()
		default:
			respond(w, 429, map[string]string{"error": "Aguarde antes de tentar novamente."})
			return
		}
		var input struct{ Username, Password, Token string }
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
			respond(w, 400, map[string]string{"error": "Formulário inválido."})
			return
		}
		input.Username = strings.TrimSpace(input.Username)
		if len(input.Username) < 3 || len(input.Username) > 64 || len(input.Password) < 12 || len(input.Password) > 256 {
			respond(w, 400, map[string]string{"error": "Use um usuário de 3 a 64 caracteres e uma senha de 12 a 256 bytes."})
			return
		}
		var salt = make([]byte, 16)
		var expected = make([]byte, 32)
		if setup {
			if len(a.bootstrap) < 24 || subtle.ConstantTimeCompare([]byte(input.Token), []byte(a.bootstrap)) != 1 {
				respond(w, 403, map[string]string{"error": "Token de instalação inválido."})
				return
			}
			rand.Read(salt)
		} else {
			err := a.db.QueryRowContext(r.Context(), "SELECT salt,password_hash FROM users WHERE username=?", input.Username).Scan(&salt, &expected)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				respond(w, 500, map[string]string{"error": "Banco indisponível."})
				return
			}
		}
		derived, err := pbkdf2.Key(sha256.New, input.Password, salt, 600000, 32)
		if err != nil {
			respond(w, 500, map[string]string{"error": "Falha na autenticação."})
			return
		}
		if !setup && subtle.ConstantTimeCompare(derived, expected) != 1 {
			timer := time.NewTimer(time.Second)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-r.Context().Done():
				return
			}
			respond(w, 401, map[string]string{"error": "Usuário ou senha inválidos."})
			return
		}
		if err := a.issueSession(r.Context(), w, input.Username, setup, salt, derived); err != nil {
			if errors.Is(err, errSetupDone) {
				respond(w, 409, map[string]string{"error": "O primeiro acesso já foi configurado."})
				return
			}
			respond(w, 500, map[string]string{"error": "Falha ao gravar a sessão."})
			return
		}
		respond(w, 200, map[string]string{"username": input.Username})
	}
}

var errSetupDone = errors.New("first access already configured")

func (a *application) issueSession(ctx context.Context, w http.ResponseWriter, name string, setup bool, salt, hash []byte) error {
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(token))
	expires := time.Now().Add(12 * time.Hour)
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if setup {
		result, err := tx.ExecContext(ctx, "INSERT INTO users VALUES(1,?,?,?) ON CONFLICT(id) DO NOTHING", name, salt, hash)
		if err != nil {
			return err
		}
		if rows, err := result.RowsAffected(); err != nil || rows != 1 {
			return errSetupDone
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<=?", time.Now().Unix()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO sessions VALUES(?,1,?)", digest[:], expires.Unix()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.setCookie(w, token, expires, 0)
	return nil
}

func (a *application) setCookie(w http.ResponseWriter, value string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteStrictMode, Expires: expires, MaxAge: maxAge})
}

func (a *application) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		digest := sha256.Sum256([]byte(cookie.Value))
		if _, err := a.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE token_hash=?", digest[:]); err != nil {
			respond(w, 500, map[string]string{"error": "Falha ao revogar a sessão."})
			return
		}
	}
	a.setCookie(w, "", time.Unix(0, 0), -1)
	respond(w, 200, map[string]bool{"ok": true})
}

func (a *application) routerStatus(w http.ResponseWriter, r *http.Request) {
	if a.username(r) == "" {
		respond(w, 401, map[string]string{"error": "Entre para consultar o diagnóstico."})
		return
	}
	if a.router == nil {
		respond(w, 200, map[string]string{"status": "unconfigured"})
		return
	}
	resource, err := a.router.resource(r.Context())
	if err != nil {
		respond(w, 502, map[string]string{"error": "Não foi possível consultar o RouterOS. Verifique a conexão, o certificado e a conta de leitura."})
		return
	}
	respond(w, 200, map[string]any{"status": "connected", "resource": resource, "protocol": a.router.protocol})
}
