package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func fixtureRows() map[string][]map[string]string {
	stations := []map[string]string{}
	for n := 1; n <= 61; n++ {
		radio, ssid := "dynamic-office", "Office"
		if n > 14 {
			radio, ssid = "dynamic-iot", "IoT"
		}
		stations = append(stations, map[string]string{"mac-address": fmt.Sprintf("02:00:00:00:00:%02x", n), "interface": radio, "ssid": ssid})
	}
	stations = append(stations, map[string]string{"mac-address": "02:00:00:00:01:01", "interface": "dynamic-outside", "ssid": "Outside"})
	return map[string][]map[string]string{
		"/rest/system/resource":                   {{"version": "7.26", "board-name": "fixture"}},
		"/rest/system/identity":                   {{"name": "test-router"}},
		"/rest/interface":                         {{".id": "*1", "name": "vlan2", "rx-byte": "100", "tx-byte": "200"}},
		"/rest/interface/vlan":                    {{"name": "vlan2", "vlan-id": "2"}, {"name": "vlan5", "vlan-id": "5"}, {"name": "vlan9", "vlan-id": "9"}},
		"/rest/ip/dhcp-server":                    {{"name": "lan", "interface": "vlan2"}},
		"/rest/ip/dhcp-server/lease":              {{"active-server": "lan", "active-address": "192.168.2.10", "active-mac-address": "02:00:00:00:00:01", "status": "bound"}},
		"/rest/ip/arp":                            {{"mac-address": "02:00:00:00:02:01", "interface": "vlan2", "address": "192.168.2.20", "status": "reachable"}},
		"/rest/interface/wifi/registration-table": stations,
		"/rest/interface/wifi":                    {{"name": "dynamic-office", "datapath.vlan-id": "2", "configuration.ssid": "Office"}, {"name": "dynamic-iot", "datapath": "iot", "configuration.ssid": "IoT"}, {"name": "dynamic-outside", "datapath.vlan-id": "9"}},
		"/rest/interface/wifi/datapath":           {{"name": "iot", "vlan-id": "5"}},
	}
}
func listenFixture(t *testing.T, config *tls.Config, handle func(net.Conn)) string {
	t.Helper()
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	var l net.Listener = listener
	if config != nil {
		l = tls.NewListener(l, config)
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			wg.Go(func() { defer c.Close(); c.SetDeadline(time.Now().Add(5 * time.Second)); handle(c) })
		}
	})
	t.Cleanup(func() { l.Close(); wg.Wait() })
	return l.Addr().String()
}
func nativeFixture(t *testing.T, rows map[string][]map[string]string, config *tls.Config, auths *atomic.Int64) string {
	t.Helper()
	return listenFixture(t, config, func(c net.Conn) {
		rd := bufio.NewReader(c)
		budget := wireLimit
		login, e := readSentence(rd, &budget)
		if e != nil {
			return
		}
		auths.Add(1)
		if len(login) != 3 || login[0] != "/login" || login[1] != "=name=fixture-user" || login[2] != "=password="+strings.Repeat("fixture-", 3) {
			_ = writeSentence(c, "!trap", "=message=redacted")
			return
		}
		if writeSentence(c, "!done") != nil {
			return
		}
		command, e := readSentence(rd, &budget)
		if e != nil {
			return
		}
		if len(command) != 2 || !strings.HasSuffix(command[0], "/print") || !strings.HasPrefix(command[1], "=.proplist=") {
			t.Error("unexpected command")
			return
		}
		path := "/rest" + strings.TrimSuffix(command[0], "/print")
		if !readPaths[path] {
			t.Error("unexpected path")
			return
		}
		data := rows[path]
		if len(data) == 0 {
			if writeSentence(c, "!empty") != nil {
				return
			}
		}
		for _, row := range data {
			words := []string{"!re"}
			for k, v := range row {
				words = append(words, "="+k+"="+v)
			}
			if writeSentence(c, words...) != nil {
				return
			}
		}
		_ = writeSentence(c, "!done")
	})
}
func sshFixture(t *testing.T, rows map[string][]map[string]string, auths *atomic.Int64) (string, string, string) {
	t.Helper()
	_, hostPrivate, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	host, e := ssh.NewSignerFromKey(hostPrivate)
	if e != nil {
		t.Fatal(e)
	}
	private, e := newSSHPrivateKey()
	if e != nil {
		t.Fatal(e)
	}
	client, e := ssh.ParsePrivateKey([]byte(private))
	if e != nil {
		t.Fatal(e)
	}
	config := &ssh.ServerConfig{PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		auths.Add(1)
		if meta.User() == "fixture-user" && bytes.Equal(key.Marshal(), client.PublicKey().Marshal()) {
			return &ssh.Permissions{}, nil
		}
		return nil, errors.New("denied")
	}}
	config.AddHostKey(host)
	address := listenFixture(t, nil, func(raw net.Conn) {
		c, channels, requests, e := ssh.NewServerConn(raw, config)
		if e != nil {
			return
		}
		defer c.Close()
		go ssh.DiscardRequests(requests)
		for ch := range channels {
			if ch.ChannelType() != "session" {
				ch.Reject(ssh.UnknownChannelType, "fixture only")
				continue
			}
			channel, reqs, e := ch.Accept()
			if e != nil {
				return
			}
			for req := range reqs {
				if req.Type != "exec" {
					req.Reply(false, nil)
					continue
				}
				var p struct{ Command string }
				if ssh.Unmarshal(req.Payload, &p) != nil {
					req.Reply(false, nil)
					break
				}
				path := ""
				for allowed := range readPaths {
					menu := strings.TrimPrefix(allowed, "/rest")
					if strings.Contains(p.Command, menu+"/print as-value ") || strings.Contains(p.Command, menu+"/get ") {
						path = allowed
						break
					}
				}
				if path == "" {
					t.Error("unexpected SSH command")
					req.Reply(false, nil)
					break
				}
				req.Reply(true, nil)
				result := rows[path]
				if result == nil {
					result = []map[string]string{}
				}
				if path == "/rest/system/resource" || path == "/rest/system/identity" {
					_ = json.NewEncoder(channel).Encode(result[0])
				} else {
					_ = json.NewEncoder(channel).Encode(result)
				}
				channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
				break
			}
			channel.Close()
		}
	})
	return address, ssh.FingerprintSHA256(host.PublicKey()), private
}
func TestWireLengthAndInvalidResponse(t *testing.T) {
	for _, n := range []uint32{0, 127, 128, 16383, 16384, 2097151, 2097152, 268435455, 268435456, 0xffffffff} {
		got, e := decodeWordLength(bufio.NewReader(bytes.NewReader(encodeWordLength(n))))
		if e != nil || got != n {
			t.Fatalf("length %d became %d", n, got)
		}
	}
	if got := encodeWordLength(128); !bytes.Equal(got, []byte{0x80, 0x80}) {
		t.Fatal("wire framing mismatch")
	}
	if _, e := decodeWordLength(bufio.NewReader(bytes.NewReader([]byte{0xf8}))); e == nil {
		t.Fatal("reserved control byte accepted")
	}
	budget := wireLimit
	if _, e := readSentence(bufio.NewReader(bytes.NewReader(encodeWordLength(wireLimit+1))), &budget); e == nil {
		t.Fatal("oversized word accepted")
	}
	var b bytes.Buffer
	writeSentence(&b, "!trap", "=message=example-secret")
	writeSentence(&b, "!done")
	if _, e := readReply(bufio.NewReader(&b), true); !errors.Is(e, errTransportAuth) || strings.Contains(e.Error(), "example-secret") {
		t.Fatal("auth error exposed or ignored")
	}
}
func TestAllTransportsInventoryEquivalence(t *testing.T) {
	rows := fixtureRows()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || !readPaths[r.URL.Path] {
			t.Error("invalid REST query")
			http.Error(w, "invalid", 400)
			return
		}
		data := rows[r.URL.Path]
		if data == nil {
			data = []map[string]string{}
		}
		json.NewEncoder(w).Encode(data)
	}))
	defer srv.Close()
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	tlsServer := &tls.Config{Certificates: srv.TLS.Certificates, MinVersion: tls.VersionTLS12}
	tlsClient := &tls.Config{RootCAs: roots, ServerName: "127.0.0.1", MinVersion: tls.VersionTLS12}
	var auths atomic.Int64
	native := nativeFixture(t, rows, nil, &auths)
	secure := nativeFixture(t, rows, tlsServer, &auths)
	sshAddr, pin, private := sshFixture(t, rows, &auths)
	pass := strings.Repeat("fixture-", 3)
	candidates := []*router{
		{endpoint: srv.URL, client: srv.Client(), protocol: "rest"},
		{transport: &nativeTransport{address: native, user: "fixture-user", password: pass}, protocol: "api", gate: make(chan struct{}, 4)},
		{transport: &nativeTransport{address: secure, user: "fixture-user", password: pass, tlsConfig: tlsClient}, protocol: "api-ssl", gate: make(chan struct{}, 4)},
		{transport: &sshTransport{address: sshAddr, user: "fixture-user", private: private, fingerprint: pin}, protocol: "ssh", gate: make(chan struct{}, 4)},
	}
	for _, r := range candidates {
		t.Run(r.protocol, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			resource, checks, e := transportDiagnostic(ctx, r)
			if e != nil || resource["version"] != "7.26" || len(checks) < 10 {
				t.Fatalf("diagnostic failed: %v", e)
			}
			db, e := openDatabase(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer db.Close()
			i := inventory{db: db, router: r, managed: map[string]bool{"vlan2": true, "vlan5": true}}
			m := syncReport{}
			discovered, partial, e := i.discover(t.Context(), &m)
			if e != nil || partial || len(discovered) != 62 || m.WiFi.Enriched != 61 || m.WiFi.Outside != 1 {
				t.Fatalf("inventory=%d partial=%v err=%v wifi=%+v", len(discovered), partial, e, m.WiFi)
			}
			counts := map[string]int{}
			for _, d := range discovered {
				for _, ssid := range d.SSIDs {
					counts[ssid]++
				}
			}
			if counts["Office"] != 14 || counts["IoT"] != 47 || len(counts) != 2 {
				t.Fatal("SSID scope mismatch")
			}
		})
	}
	before := auths.Load()
	wrongTLS := &nativeTransport{address: secure, user: "fixture-user", password: pass, tlsConfig: &tls.Config{RootCAs: roots, ServerName: "wrong.example", MinVersion: tls.VersionTLS12}}
	if _, e := wrongTLS.read(t.Context(), "/rest/system/resource", "version"); !errors.Is(e, errTransportTLS) {
		t.Fatal("invalid TLS accepted")
	}
	wrongSSH := &sshTransport{address: sshAddr, user: "fixture-user", private: private, fingerprint: "SHA256:" + strings.Repeat("A", 43)}
	if _, e := wrongSSH.read(t.Context(), "/rest/system/resource", "version"); !errors.Is(e, errSSHIdentity) {
		t.Fatalf("wrong fingerprint: %v", e)
	}
	if auths.Load() != before {
		t.Fatal("credentials sent before host verification")
	}
	wrongAPI := &nativeTransport{address: native, user: "fixture-user", password: "wrong-password-only"}
	if _, e := wrongAPI.read(t.Context(), "/rest/system/resource", "version"); !errors.Is(e, errTransportAuth) {
		t.Fatal("invalid API credential accepted")
	}
	for _, path := range []string{"/rest/system/reboot", "/rest/user", "/rest/interface; /system/reboot"} {
		if readAllowed(path, "name") || sshReadCommand(path, "name") != "" {
			t.Fatal("unapproved menu accepted")
		}
	}
	if readAllowed("/rest/interface", "name; reboot") {
		t.Fatal("unapproved property accepted")
	}
}
func TestTransportScriptsAndVault(t *testing.T) {
	t.Setenv("JEKITIK_CONFIG_KEY_FILE", "")
	key, e := newSSHPrivateKey()
	if e != nil {
		t.Fatal(e)
	}
	password := strings.Repeat("b", 64)
	base := onboardingConfig{Protocol: "api", ConnectIP: "192.168.88.1", Source: "192.168.88.10", Username: "jekitik-demo", Port: 8728, Isolated: true, Password: password}
	for _, protocol := range []string{"api", "api-ssl", "ssh"} {
		c := base
		c.Protocol = protocol
		c.Port = defaultPort(protocol)
		c.Isolated = protocol == "api"
		if protocol == "ssh" {
			c.Password = ""
			c.PrivateKey = key
			c.Fingerprint = "SHA256:" + strings.Repeat("A", 43)
		}
		script := integrationScript(c)
		if script == "" || !strings.Contains(script, "/32") || strings.Contains(script, "/ip/service/set") || strings.Contains(script, "policy=read,write") || strings.Contains(script, "PRIVATE KEY") {
			t.Fatalf("unsafe script %s", protocol)
		}
		if protocol == "ssh" && (!strings.Contains(script, "ssh-ed25519") || !strings.Contains(script, "policy=read,ssh")) {
			t.Fatal("missing SSH public key")
		}
		dir := t.TempDir()
		if e = saveOnboarding(dir, "router-connection.json", c); e != nil {
			t.Fatal(e)
		}
		encrypted, e := os.ReadFile(filepath.Join(dir, "router-connection.json"))
		if e != nil || !bytes.HasPrefix(encrypted, configMagic) || bytes.Contains(encrypted, []byte(password)) || bytes.Contains(encrypted, []byte("PRIVATE KEY")) {
			t.Fatal("plaintext persisted")
		}
		if got, e := readOnboarding(dir, "router-connection.json"); e != nil || got != c {
			t.Fatalf("encrypted config not restored: %v", e)
		}
		encrypted[len(encrypted)-1] ^= 1
		if e = os.WriteFile(filepath.Join(dir, "router-connection.json"), encrypted, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = readOnboarding(dir, "router-connection.json"); e == nil {
			t.Fatal("tampered config accepted")
		}
	}
	invalid := base
	invalid.Isolated = false
	if validateOnboarding(invalid) == nil {
		t.Fatal("plain API without consent")
	}
	invalid = base
	invalid.ConnectIP = "1.1.1.1"
	if validateOnboarding(invalid) == nil {
		t.Fatal("public IP accepted")
	}
	old := onboardingConfig{URL: "https://example.local", Source: base.Source, Username: base.Username, Password: password}
	dir := t.TempDir()
	raw, _ := json.Marshal(old)
	if e = os.WriteFile(filepath.Join(dir, "router-connection.json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	got, e := readOnboarding(dir, "router-connection.json")
	if e != nil || got != old {
		t.Fatal("legacy REST lost")
	}
	if e = migrateLegacyConfig(dir, got); e != nil {
		t.Fatal(e)
	}
	raw, e = os.ReadFile(filepath.Join(dir, "router-connection.json"))
	if e != nil || !bytes.HasPrefix(raw, configMagic) {
		t.Fatal("legacy migration not encrypted")
	}
	got, e = readOnboarding(dir, "router-connection.json")
	if e != nil || got != old {
		t.Fatal("legacy migration corrupted config")
	}
}
