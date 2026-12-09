package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

type routerHTTPError int

func (e routerHTTPError) Error() string { return fmt.Sprintf("RouterOS respondeu HTTP %d", int(e)) }

type router struct {
	gate                         chan struct{}
	endpoint, username, password string
	client                       *http.Client
	transport                    readTransport
	protocol                     string
}

func configuredRouter() (*router, error) {
	raw, user := os.Getenv("JEKITIK_ROUTER_URL"), os.Getenv("JEKITIK_ROUTER_USER")
	password, err := configuredSecret("JEKITIK_ROUTER_PASSWORD")
	if err != nil {
		return nil, err
	}
	if raw == "" && user == "" && password == "" {
		return nil, nil
	}
	base, err := url.Parse(raw)
	if err != nil || base.Scheme != "https" || base.Hostname() == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" ||
		(base.Path != "" && base.Path != "/") || user == "" || password == "" {
		return nil, errors.New("informe uma origem RouterOS HTTPS e uma conta dedicada")
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, err
	}
	if path := os.Getenv("JEKITIK_ROUTER_CA"); path != "" {
		pem, err := os.ReadFile(path)
		if err != nil || !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("CA RouterOS inválida")
		}
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return &router{endpoint: base.String(), username: user, password: password, protocol: "rest", client: &http.Client{
		Transport: transport, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (r *router) resource(ctx context.Context) (map[string]string, error) {
	rows, err := r.read(ctx, "/rest/system/resource", "board-name,architecture-name,version,cpu,cpu-count,cpu-load,total-memory,free-memory,total-hdd-space,free-hdd-space,uptime")
	if err != nil {
		return nil, err
	}
	if len(rows) != 1 || rows[0]["version"] == "" {
		return nil, errors.New("invalid resource response")
	}
	return rows[0], nil
}

func (r *router) closeIdle() {
	if r.client != nil {
		r.client.CloseIdleConnections()
	}
}

func (r *router) read(ctx context.Context, path, properties string) ([]map[string]string, error) {
	if r.transport != nil {
		if r.gate != nil {
			select {
			case r.gate <- struct{}{}:
				defer func() { <-r.gate }()
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return r.transport.read(ctx, path, properties)
	}
	endpoint, err := url.Parse(r.endpoint)
	if err != nil {
		return nil, err
	}
	endpoint.Path = path
	endpoint.RawPath = ""
	query := url.Values{".proplist": {properties}}
	endpoint.RawQuery = query.Encode()
	method := http.MethodGet
	var body io.Reader
	if path == "/rest/interface/stats" {
		if !readAllowed(path, properties) {
			return nil, errTransportRead
		}
		endpoint.Path = "/rest/interface/print"
		endpoint.RawQuery = ""
		data, _ := json.Marshal(map[string]string{"stats": "", ".proplist": properties})
		method = http.MethodPost
		body = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)
	if err != nil {
		return nil, err
	}
	if path == "/rest/interface/stats" {
		request.Header.Set("Content-Type", "application/json")
	}
	request.SetBasicAuth(r.username, r.password)
	response, err := r.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, routerHTTPError(response.StatusCode)
	}
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || len(data) > limit {
		return nil, errors.New("resposta RouterOS inválida ou excessiva")
	}
	if path == "/rest/system/resource" {
		var singleton map[string]string
		if err := json.Unmarshal(data, &singleton); err == nil && singleton != nil {
			return []map[string]string{singleton}, nil
		}
	}
	var rows []map[string]string
	if err := json.Unmarshal(data, &rows); err != nil || rows == nil {
		return nil, errors.New("formato RouterOS inválido")
	}
	return rows, nil
}
