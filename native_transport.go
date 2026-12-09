package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type readTransport interface {
	read(context.Context, string, string) ([]map[string]string, error)
}

var errTransportAuth = errors.New("autenticação RouterOS recusada")
var errTransportRead = errors.New("consulta RouterOS recusada ou não suportada")
var errTransportProtocol = errors.New("resposta RouterOS inválida")
var errTransportTLS = errors.New("identidade TLS não confirmada")

// All transports are restricted to the fixed inventory paths and safe property names.
var readPaths = map[string]bool{
	"/rest/interface/stats":       true,
	"/rest/interface/list/member": true, "/rest/ip/dhcp-client": true, "/rest/interface/pppoe-client": true,
	"/rest/ip/dhcp-server/network": true,
	"/rest/ip/dns/cache":           true,
	"/rest/system/resource":        true, "/rest/system/identity": true,
	"/rest/interface": true, "/rest/interface/vlan": true,
	"/rest/ip/address": true, "/rest/ipv6/address": true,
	"/rest/ip/dhcp-server": true, "/rest/ip/dhcp-server/lease": true, "/rest/ip/arp": true,
	"/rest/ipv6/neighbor": true, "/rest/interface/wifi/registration-table": true,
	"/rest/caps-man/registration-table": true, "/rest/interface/wireless/registration-table": true,
	"/rest/interface/wifi": true, "/rest/interface/wifi/datapath": true, "/rest/interface/bridge/host": true,
	"/rest/caps-man/interface": true, "/rest/interface/wireless": true,
}

func readAllowed(path, props string) bool {
	if !readPaths[path] || props == "" || len(props) > 1024 {
		return false
	}
	for _, p := range strings.Split(props, ",") {
		if p == "" {
			return false
		}
		for _, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '.') {
				return false
			}
		}
	}
	return true
}

const wireLimit = 4 << 20

type nativeTransport struct {
	address, user, password string
	tlsConfig               *tls.Config
}

func encodeWordLength(n uint32) []byte {
	switch {
	case n < 0x80:
		return []byte{byte(n)}
	case n < 0x4000:
		return []byte{byte(n>>8) | 0x80, byte(n)}
	case n < 0x200000:
		return []byte{byte(n>>16) | 0xc0, byte(n >> 8), byte(n)}
	case n < 0x10000000:
		return []byte{byte(n>>24) | 0xe0, byte(n >> 16), byte(n >> 8), byte(n)}
	default:
		return []byte{0xf0, byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}
	}
}
func decodeWordLength(r *bufio.Reader) (uint32, error) {
	b, e := r.ReadByte()
	if e != nil {
		return 0, e
	}
	var n uint32
	var extra int
	switch {
	case b < 0x80:
		return uint32(b), nil
	case b < 0xc0:
		n = uint32(b & 0x3f)
		extra = 1
	case b < 0xe0:
		n = uint32(b & 0x1f)
		extra = 2
	case b < 0xf0:
		n = uint32(b & 0x0f)
		extra = 3
	case b == 0xf0:
		var v [4]byte
		if _, e = io.ReadFull(r, v[:]); e != nil {
			return 0, e
		}
		return binary.BigEndian.Uint32(v[:]), nil
	default:
		return 0, errTransportProtocol
	}
	for range extra {
		x, e := r.ReadByte()
		if e != nil {
			return 0, e
		}
		n = n<<8 | uint32(x)
	}
	return n, nil
}
func writeSentence(w io.Writer, words ...string) error {
	for _, word := range words {
		if word == "" || len(word) > wireLimit {
			return errTransportProtocol
		}
		if _, e := w.Write(encodeWordLength(uint32(len(word)))); e != nil {
			return e
		}
		if _, e := io.WriteString(w, word); e != nil {
			return e
		}
	}
	_, e := w.Write([]byte{0})
	return e
}
func readSentence(r *bufio.Reader, budget *int) ([]string, error) {
	var words []string
	for {
		n, e := decodeWordLength(r)
		if e != nil {
			return nil, e
		}
		if n == 0 {
			return words, nil
		}
		if n > wireLimit || int(n) > *budget || len(words) >= 1024 {
			return nil, errTransportProtocol
		}
		*budget -= int(n) + 5
		b := make([]byte, n)
		if _, e = io.ReadFull(r, b); e != nil {
			return nil, e
		}
		words = append(words, string(b))
	}
}
func readReply(r *bufio.Reader, login bool) ([]map[string]string, error) {
	budget := wireLimit
	rows := make([]map[string]string, 0)
	for sentence := 0; sentence < 65536; sentence++ {
		words, e := readSentence(r, &budget)
		if e != nil || len(words) == 0 {
			return nil, errTransportProtocol
		}
		switch words[0] {
		case "!trap", "!fatal":
			if login {
				return nil, errTransportAuth
			}
			return nil, errTransportRead
		case "!done":
			if login && len(words) > 1 {
				return nil, errTransportAuth
			} // reject legacy challenge login
			return rows, nil
		case "!empty":
			if login {
				return nil, errTransportAuth
			}
		case "!re":
			if login {
				return nil, errTransportAuth
			}
			row := map[string]string{}
			for _, word := range words[1:] {
				if !strings.HasPrefix(word, "=") {
					continue
				}
				key, value, ok := strings.Cut(word[1:], "=")
				if !ok || key == "" {
					return nil, errTransportProtocol
				}
				row[key] = value
			}
			rows = append(rows, row)
		default:
			return nil, errTransportProtocol
		}
	}
	return nil, errTransportProtocol
}
func connectionDeadline(ctx context.Context) time.Time {
	deadline := time.Now().Add(5 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	return deadline
}
func (t *nativeTransport) read(ctx context.Context, path, props string) ([]map[string]string, error) {
	if !readAllowed(path, props) {
		return nil, errTransportRead
	}
	ctx, cancel := context.WithDeadline(ctx, connectionDeadline(ctx))
	defer cancel()
	dial := net.Dialer{Timeout: 3 * time.Second}
	raw, e := dial.DialContext(ctx, "tcp4", t.address)
	if e != nil {
		return nil, errRESTTCP
	}
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	raw.SetDeadline(connectionDeadline(ctx))
	var c net.Conn = raw
	if t.tlsConfig != nil {
		tc := tls.Client(raw, t.tlsConfig.Clone())
		if e = tc.HandshakeContext(ctx); e != nil {
			return nil, errTransportTLS
		}
		c = tc
	}
	reader := bufio.NewReader(c)
	if e = writeSentence(c, "/login", "=name="+t.user, "=password="+t.password); e != nil {
		return nil, errTransportProtocol
	}
	if _, e = readReply(reader, true); e != nil {
		return nil, e
	}
	words := []string{strings.TrimPrefix(path, "/rest") + "/print", "=.proplist=" + props}
	if path == "/rest/interface/stats" {
		words = []string{"/interface/print", "=stats=", "=.proplist=" + props}
	}
	if e = writeSentence(c, words...); e != nil {
		return nil, errTransportProtocol
	}
	return readReply(reader, false)
}
func defaultPort(protocol string) int {
	switch protocol {
	case "api":
		return 8728
	case "api-ssl":
		return 8729
	case "ssh":
		return 22
	default:
		return 443
	}
}
func protocolName(c onboardingConfig) string {
	if c.Protocol == "" {
		return "rest"
	}
	return c.Protocol
}
func nativeRouter(c onboardingConfig) (*router, error) {
	if !validRESTPassword(c.Password) {
		return nil, errTransportAuth
	}
	t := &nativeTransport{address: net.JoinHostPort(c.ConnectIP, strconv.Itoa(c.Port)), user: restUsername(c), password: c.Password}
	if protocolName(c) == "api-ssl" {
		roots, e := x509.SystemCertPool()
		if e != nil {
			return nil, errTransportTLS
		}
		if c.CA != "" && !roots.AppendCertsFromPEM([]byte(c.CA)) {
			return nil, errTransportTLS
		}
		host := c.TLSHost
		if host == "" {
			host = c.ConnectIP
		}
		t.tlsConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12, ServerName: host}
	}
	return &router{transport: t, gate: make(chan struct{}, 4), protocol: protocolName(c)}, nil
}
