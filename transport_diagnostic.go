package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type connectionCheck struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Detail string `json:"detail,omitempty"`
}
type checkSource struct {
	label, path, props string
	required           bool
}

var integrationChecks = []checkSource{
	{"Identidade", "/rest/system/identity", "name", true},
	{"Interfaces", "/rest/interface", "name", true},
	{"Servidores DHCP", "/rest/ip/dhcp-server", "name", true},
	{"Leases DHCP", "/rest/ip/dhcp-server/lease", "address", true},
	{"ARP", "/rest/ip/arp", "address", true},
	{"VLANs", "/rest/interface/vlan", "name", true},
	{"IPv6 Neighbor", "/rest/ipv6/neighbor", "address", false},
	{"Wi-Fi", "/rest/interface/wifi/registration-table", "mac-address", false},
	{"CAPsMAN legado", "/rest/caps-man/registration-table", "mac-address", false},
	{"Wireless legado", "/rest/interface/wireless/registration-table", "mac-address", false},
	{"Contadores de interfaces", "/rest/interface", "name,rx-byte,tx-byte", false},
}

func transportDiagnostic(ctx context.Context, candidate *router) (map[string]string, []connectionCheck, error) {
	checks := []connectionCheck{}
	resource, e := candidate.resource(ctx)
	if e != nil {
		detail := restConnectionError(e)
		return nil, append(checks, connectionCheck{"Conexão, autenticação e recursos", "failed", detail}), errors.New(detail)
	}
	checks = append(checks, connectionCheck{"Conexão TCP e autenticação", "ok", ""})
	if candidate.protocol == "api" {
		checks = append(checks, connectionCheck{"Criptografia", "unavailable", "API sem TLS; aceite explícito obrigatório."})
	} else {
		checks = append(checks, connectionCheck{"Canal criptografado e identidade do servidor", "ok", ""})
	}
	checks = append(checks, connectionCheck{"Recursos RouterOS", "ok", ""})
	results := make([]connectionCheck, len(integrationChecks))
	failed := make([]bool, len(integrationChecks))
	var group sync.WaitGroup
	limit := make(chan struct{}, 4)
	for i, s := range integrationChecks {
		group.Go(func() {
			select {
			case limit <- struct{}{}:
				defer func() { <-limit }()
			case <-ctx.Done():
				results[i] = connectionCheck{s.label, "unavailable", "Tempo de diagnóstico esgotado."}
				failed[i] = s.required
				return
			}
			rows, e := candidate.read(ctx, s.path, s.props)
			if e == nil && s.label == "Identidade" && (len(rows) != 1 || rows[0]["name"] == "") {
				e = errTransportProtocol
			}
			if e == nil && s.label == "Contadores de interfaces" {
				found := false
				for _, row := range rows {
					if row["rx-byte"] != "" && row["tx-byte"] != "" {
						found = true
						break
					}
				}
				if !found {
					e = errTransportRead
				}
			}
			if e != nil {
				state := "unavailable"
				if s.required {
					state = "failed"
					failed[i] = true
				}
				results[i] = connectionCheck{s.label, state, restConnectionError(e)}
				return
			}
			results[i] = connectionCheck{s.label, "ok", ""}
		})
	}
	group.Wait()
	checks = append(checks, results...)
	for i, bad := range failed {
		if bad {
			return resource, checks, errors.New("Leitura obrigatória indisponível: " + integrationChecks[i].label + ".")
		}
	}
	return resource, checks, nil
}

func (a *application) rollbackOnboarding(w http.ResponseWriter, r *http.Request) {
	if !a.onboardingAvailable(w) {
		return
	}
	if a.router == nil {
		respond(w, 409, map[string]string{"error": "Não há conexão ativa para restaurar."})
		return
	}
	var input struct{ Confirm bool }
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF || !input.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme a restauração da conexão anterior."})
		return
	}
	old, e := readOnboarding(a.dataDir, "router-previous.json")
	if e != nil {
		respond(w, 409, map[string]string{"error": "Conexão anterior indisponível."})
		return
	}
	candidate, e := onboardingRouter(old)
	if e != nil {
		respond(w, 400, map[string]string{"error": "Configuração anterior inválida."})
		return
	}
	defer candidate.closeIdle()
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	_, checks, e := transportDiagnostic(ctx, candidate)
	if e != nil {
		respond(w, 502, map[string]any{"error": e.Error(), "checks": checks})
		return
	}
	current, e := readOnboarding(a.dataDir, "router-connection.json")
	if e != nil || saveOnboarding(a.dataDir, "router-swap.json", old) != nil {
		respond(w, 500, map[string]string{"error": "Falha ao preparar restauração."})
		return
	}
	defer os.Remove(filepath.Join(a.dataDir, "router-swap.json"))
	if saveOnboarding(a.dataDir, "router-previous.json", current) != nil {
		respond(w, 500, map[string]string{"error": "Falha ao preservar conexão atual."})
		return
	}
	if e = os.Rename(filepath.Join(a.dataDir, "router-swap.json"), filepath.Join(a.dataDir, "router-connection.json")); e != nil {
		// The active file was not changed. Restore the previous copy when possible.
		_ = saveOnboarding(a.dataDir, "router-previous.json", old)
		respond(w, 500, map[string]string{"error": "Falha ao confirmar restauração."})
		return
	}
	a.activationPending = true
	respond(w, 200, map[string]any{"connected": true, "restartRequired": true, "checks": checks})
}

type discoveredService struct {
	Protocol    string `json:"protocol"`
	Port        int    `json:"port"`
	TCP         bool   `json:"tcp"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

func observedSSHKey(ctx context.Context, address string) string {
	dial := net.Dialer{Timeout: time.Second}
	raw, e := dial.DialContext(ctx, "tcp4", address)
	if e != nil {
		return ""
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	raw.SetDeadline(time.Now().Add(2 * time.Second))
	observed := ""
	// Stop at the public host key, before user authentication.
	config := &ssh.ClientConfig{User: "jekitik-discovery", HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
		observed = ssh.FingerprintSHA256(key)
		return errSSHIdentity
	}}
	conn, _, _, e := ssh.NewClientConn(raw, address, config)
	if e == nil {
		conn.Close()
		return ""
	}
	return observed
}
func (a *application) discoverServices(w http.ResponseWriter, r *http.Request) {
	ip := strings.TrimSpace(os.Getenv("JEKITIK_DEFAULT_REST_IP"))
	if !validPrivateIP(ip) {
		respond(w, 409, map[string]string{"error": "Gateway privado não informado pelo instalador."})
		return
	}
	services := []discoveredService{{Protocol: "ssh", Port: 22}, {Protocol: "api", Port: 8728}, {Protocol: "api-ssl", Port: 8729}, {Protocol: "rest", Port: 443}, {Protocol: "rest", Port: 8443}, {Protocol: "rest", Port: 9443}, {Protocol: "rest", Port: 10443}}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	var group sync.WaitGroup
	for i := range services {
		group.Go(func() {
			s := &services[i]
			address := net.JoinHostPort(ip, strconv.Itoa(s.Port))
			dial := net.Dialer{Timeout: time.Second}
			raw, e := dial.DialContext(ctx, "tcp4", address)
			if e != nil {
				return
			}
			raw.Close()
			s.TCP = true
			if s.Protocol == "ssh" {
				s.Fingerprint = observedSSHKey(ctx, address)
			}
		})
	}
	group.Wait()
	respond(w, 200, map[string]any{"gateway": ip, "services": services})
}
