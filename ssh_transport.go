package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

var errSSHIdentity = errors.New("fingerprint SSH não corresponde")

func validFingerprint(s string) bool {
	if !strings.HasPrefix(s, "SHA256:") {
		return false
	}
	b, e := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(s, "SHA256:"))
	return e == nil && len(b) == 32
}
func newSSHPrivateKey() (string, error) {
	_, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return "", e
	}
	der, e := x509.MarshalPKCS8PrivateKey(priv)
	if e != nil {
		return "", e
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), nil
}
func sshPublicKey(private string) (string, error) {
	s, e := ssh.ParsePrivateKey([]byte(private))
	if e != nil {
		return "", errTransportAuth
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(s.PublicKey()))), nil
}

type sshTransport struct{ address, user, password, private, fingerprint string }

func (t *sshTransport) auth() ([]ssh.AuthMethod, error) {
	if t.private != "" {
		signer, e := ssh.ParsePrivateKey([]byte(t.private))
		if e != nil {
			return nil, errTransportAuth
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	}
	if !validRESTPassword(t.password) {
		return nil, errTransportAuth
	}
	return []ssh.AuthMethod{ssh.Password(t.password)}, nil
}
func (t *sshTransport) hostKey(_ string, _ net.Addr, key ssh.PublicKey) error {
	if subtle.ConstantTimeCompare([]byte(ssh.FingerprintSHA256(key)), []byte(t.fingerprint)) != 1 {
		return errSSHIdentity
	}
	return nil
}
func sshRouter(c onboardingConfig) (*router, error) {
	t := &sshTransport{address: net.JoinHostPort(c.ConnectIP, strconv.Itoa(c.Port)), user: restUsername(c), password: c.Password, private: c.PrivateKey, fingerprint: c.Fingerprint}
	if _, e := t.auth(); e != nil {
		return nil, e
	}
	return &router{transport: t, gate: make(chan struct{}, 4), protocol: "ssh"}, nil
}

type limitedOutput struct{ buf bytes.Buffer }

func (w *limitedOutput) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > wireLimit {
		return 0, errTransportProtocol
	}
	return w.buf.Write(p)
}
func (t *sshTransport) read(ctx context.Context, path, props string) ([]map[string]string, error) {
	if !readAllowed(path, props) {
		return nil, errTransportRead
	}
	methods, e := t.auth()
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithDeadline(ctx, connectionDeadline(ctx))
	defer cancel()
	dial := net.Dialer{}
	raw, e := dial.DialContext(ctx, "tcp4", t.address)
	if e != nil {
		return nil, errRESTTCP
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	raw.SetDeadline(connectionDeadline(ctx))
	cfg := &ssh.ClientConfig{User: t.user, Auth: methods, HostKeyCallback: t.hostKey}
	conn, channels, requests, e := ssh.NewClientConn(raw, t.address, cfg)
	if e != nil {
		if errors.Is(e, errSSHIdentity) {
			return nil, errSSHIdentity
		}
		return nil, errTransportAuth
	}
	client := ssh.NewClient(conn, channels, requests)
	defer client.Close()
	session, e := client.NewSession()
	if e != nil {
		return nil, errTransportRead
	}
	defer session.Close()
	out, stderr := &limitedOutput{}, &limitedOutput{}
	session.Stdout = out
	session.Stderr = stderr
	// All interpolated path/property tokens are allowlisted. Never execute
	// terminal text, arbitrary commands or data returned by the router.
	command := sshReadCommand(path, props)
	if e = session.Run(command); e != nil || stderr.buf.Len() != 0 {
		return nil, errTransportRead
	}
	return decodeSSHRows(out.buf.Bytes(), path)
}

// RouterOS singleton menus use get rather than print as-value.
func sshReadCommand(path, props string) string {
	if !readAllowed(path, props) {
		return ""
	}
	menu := strings.TrimPrefix(path, "/rest")
	if path == "/rest/interface/stats" {
		return ":put [:serialize to=json value=[/interface/print stats as-value proplist=" + props + "] options=json.no-string-conversion]"
	}
	if path == "/rest/system/resource" || path == "/rest/system/identity" {
		var b strings.Builder
		b.WriteString(":local result [:toarray \"\"]; ")
		for _, p := range strings.Split(props, ",") {
			b.WriteString(":onerror e in={ :set ($result->\"" + p + "\") [:tostr [" + menu + "/get " + p + "]]; } do={}; ")
		}
		b.WriteString(":put [:serialize to=json value=$result options=json.no-string-conversion]")
		return b.String()
	}
	return ":put [:serialize to=json value=[" + menu + "/print as-value proplist=" + props + "] options=json.no-string-conversion]"
}

func decodeSSHRows(data []byte, path string) ([]map[string]string, error) {
	var value any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if dec.Decode(&value) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, errTransportProtocol
	}
	var rows []any
	switch v := value.(type) {
	case []any:
		rows = v
	case map[string]any:
		if len(v) == 0 {
			return []map[string]string{}, nil
		}
		if path != "/rest/system/resource" && path != "/rest/system/identity" {
			return nil, errTransportProtocol
		}
		rows = []any{v}
	default:
		return nil, errTransportProtocol
	}
	result := make([]map[string]string, 0, len(rows))
	for _, row := range rows {
		m, ok := row.(map[string]any)
		if !ok {
			return nil, errTransportProtocol
		}
		dst := map[string]string{}
		for k, v := range m {
			switch x := v.(type) {
			case string:
				dst[k] = x
			case json.Number:
				dst[k] = x.String()
			case bool:
				dst[k] = strconv.FormatBool(x)
			case nil:
			default:
			}
		}
		result = append(result, dst)
	}
	return result, nil
}
