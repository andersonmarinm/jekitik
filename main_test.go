package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccessLifecycle(t *testing.T) {
	dir := t.TempDir()
	db, err := openDatabase(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := &application{db: db, bootstrap: "test-installation-token-only", attempts: make(chan struct{}, 1)}
	handler := app.handler()
	const origin = "http://127.0.0.1:8080"
	request := func(method, path, body, source string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", source)
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s returned %d, expected %d: %s", method, path, w.Code, want, w.Body)
		}
		return w
	}
	const login = `{"username":"operador","password":"test-password-only"}`
	const setup = `{"username":"operador","password":"test-password-only","token":"test-installation-token-only"}`
	request("GET", "/api/router", "", "", nil, 401)
	request("POST", "/api/setup", setup, "https://other.example", nil, 403)
	request("POST", "/api/setup", login, origin, nil, 403)
	created := request("POST", "/api/setup", setup, origin, nil, 200)
	cookie := created.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("session cookie is missing protections")
	}
	request("POST", "/api/setup", setup, origin, nil, 409)
	request("GET", "/api/router", "", "", cookie, 200)
	request("POST", "/api/preferences/language", `{"language":"en"}`, origin, nil, 401)
	request("POST", "/api/preferences/language", `{"language":"xx"}`, origin, cookie, 400)
	request("POST", "/api/preferences/language", `{"language":"es"}`, "https://other.example", cookie, 403)
	request("POST", "/api/preferences/language", `{"language":"es"}`, origin, cookie, 200)
	if body := request("GET", "/api/session", "", "", cookie, 200).Body.String(); !strings.Contains(body, `"language":"es"`) {
		t.Fatal("language preference not returned in session")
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
	request("GET", "/api/router", "", "", cookie, 200)
	if body := request("GET", "/api/session", "", "", cookie, 200).Body.String(); !strings.Contains(body, `"language":"es"`) {
		t.Fatal("language preference not persisted")
	}
	request("POST", "/api/preferences/language", `{"language":"auto"}`, origin, cookie, 200)
	request("POST", "/api/logout", "{}", origin, cookie, 200)
	request("GET", "/api/router", "", "", cookie, 401)
	request("POST", "/api/login", login, origin, nil, 200)
}

func TestRouterDiagnosis(t *testing.T) {
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if r.Method != http.MethodGet || r.URL.Path != "/rest/system/resource" || !ok || user != "reader" || password != "fixture" {
			t.Error("unexpected upstream request")
			w.WriteHeader(400)
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]string{{"board-name": "RB5009 fixture", "version": "7.x", "architecture-name": "arm64"}})
	}))
	defer upstream.Close()
	client := &router{endpoint: upstream.URL + "/rest/system/resource", username: "reader", password: "fixture", client: upstream.Client()}
	result, err := client.resource(t.Context())
	if err != nil || result["architecture-name"] != "arm64" {
		t.Fatalf("unexpected response: %v, %v", result, err)
	}
}

func TestResourceSingleton(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/system/resource" || r.Method != http.MethodGet {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"version":"test","board-name":"fixture"}`))
	}))
	defer server.Close()
	router := router{endpoint: server.URL, client: server.Client()}
	resource, err := router.resource(t.Context())
	if err != nil || resource["board-name"] != "fixture" {
		t.Fatalf("resource = %v, err = %v", resource, err)
	}
}

func TestResourceResponseVariants(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		valid  bool
	}{
		{200, `[{"version":"test"}]`, true}, {200, `[]`, false}, {200, `{}`, false}, {200, `null`, false}, {200, "", false}, {200, `{"cpu":"0"}`, false}, {403, `{"version":"test"}`, false},
	} {
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); w.Write([]byte(tc.body)) }))
		router := router{endpoint: server.URL, client: server.Client()}
		_, err := router.resource(t.Context())
		server.Close()
		if (err == nil) != tc.valid {
			t.Errorf("status=%d body=%q err=%v", tc.status, tc.body, err)
		}
	}
}

func TestMountedSecret(t *testing.T) {
	const key = "JEKITIK_ROUTER_PASSWORD"
	t.Setenv(key, "")
	path := filepath.Join(t.TempDir(), "mounted")
	t.Setenv(key+"_FILE", path)
	if _, err := configuredSecret(key); err == nil {
		t.Fatal("missing mount accepted")
	}
	if err := os.WriteFile(path, []byte(" fixture value \r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := configuredSecret(key); err != nil || got != " fixture value " {
		t.Fatal("mounted credential was altered")
	}
	t.Setenv(key, "fixture")
	if _, err := configuredSecret(key); err == nil {
		t.Fatal("ambiguous secret sources")
	}
}
