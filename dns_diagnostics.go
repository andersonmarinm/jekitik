package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/miekg/dns"
)

type dnsAttempt struct {
	At    int64
	Error string
	Code  string
}
type portDiagnostic struct{ Protocol, Port, Status, Code, Error string }

func dnsErrorCode(e error) string {
	switch {
	case e == nil:
		return ""
	case errors.Is(e, syscall.EACCES):
		return "permission_denied"
	case errors.Is(e, syscall.EPERM):
		return "operation_not_permitted"
	case errors.Is(e, syscall.EADDRINUSE):
		return "address_in_use"
	case errors.Is(e, syscall.EADDRNOTAVAIL):
		return "address_not_available"
	default:
		return "initialization_failed"
	}
}
func (s *dnsResolver) desiredConfig() (resolverConfig, dnsAttempt, error) {
	var c resolverConfig
	var a dnsAttempt
	var raw string
	e := s.db.QueryRow("SELECT document,attempt_at,error,code FROM dns_service_desired WHERE id=1").Scan(&raw, &a.At, &a.Error, &a.Code)
	if errors.Is(e, sql.ErrNoRows) {
		c, e = readResolverConfig(s.db)
		return c, a, e
	}
	if e != nil {
		return c, a, e
	}
	e = json.Unmarshal([]byte(raw), &c)
	return c, a, e
}
func (s *dnsResolver) saveDesired(ctx context.Context, c resolverConfig, actor string) error {
	raw, e := json.Marshal(c)
	if e != nil {
		return e
	}
	old, _, e := s.desiredConfig()
	if e != nil {
		return e
	}
	prior, _ := json.Marshal(old)
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "INSERT INTO dns_service_desired(id,document,attempt_at,error,code) VALUES(1,?,?,'','pending') ON CONFLICT(id) DO UPDATE SET document=excluded.document,attempt_at=excluded.attempt_at,error='',code='pending'", string(raw), time.Now().Unix()); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "INSERT INTO dns_service_audit(at,actor,prior,desired) VALUES(?,?,?,?)", time.Now().Unix(), actor, string(prior), string(raw)); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM dns_service_audit WHERE id NOT IN (SELECT id FROM dns_service_audit ORDER BY id DESC LIMIT 100)"); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *dnsResolver) recordAttempt(ctx context.Context, e error) error {
	msg, code := "", ""
	if e != nil {
		msg = e.Error()
		code = dnsErrorCode(e)
	}
	// The row was committed before attempting to bind. Do not lose the result on client disconnect.
	c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	_, err := s.db.ExecContext(c, "UPDATE dns_service_desired SET attempt_at=?,error=?,code=? WHERE id=1", time.Now().Unix(), msg, code)
	return err
}
func (s *dnsResolver) applyDesired(ctx context.Context, c resolverConfig, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyDesiredLocked(ctx, c, actor)
}
func (s *dnsResolver) applyDesiredLocked(ctx context.Context, c resolverConfig, actor string) error {
	ip, _ := netip.ParseAddr(s.bind)
	v, _, e := validateResolver(c, ip)
	if e != nil {
		return e
	}
	old := s.current.Load()
	// Never allow filter as the first activation or while the previous monitor is not healthy.
	if v.Mode == "filter" && (old == nil || old.Config.Mode == "disabled" || !s.live.Load() || s.failure.Load()) {
		return errors.New("valide primeiro o modo monitoramento operacional")
	}
	if e = s.saveDesired(ctx, v, actor); e != nil {
		return fmt.Errorf("não foi possível salvar configuração desejada: %w", e)
	}
	e = s.configureLocked(ctx, v, true, actor)
	if re := s.recordAttempt(ctx, e); re != nil {
		return fmt.Errorf("configuração desejada salva, falha ao registrar resultado: %w", re)
	}
	return e
}
func (s *dnsResolver) statusLocked() (map[string]any, error) {
	desired, attempt, e := s.desiredConfig()
	if e != nil {
		return nil, e
	}
	c, e := readResolverConfig(s.db)
	if e != nil {
		return nil, e
	}
	effective := "disabled"
	live := s.live.Load() && !s.failure.Load()
	if st := s.current.Load(); live && st != nil {
		effective = st.Config.Mode
	}
	state := "disabled"
	if live {
		state = "active"
	} else if desired.Mode != "disabled" || attempt.Error != "" {
		state = "failed"
	}
	if attempt.Error != "" && live {
		state = "active_previous"
	}
	s.cacheMu.Lock()
	n := len(s.cache)
	s.cacheMu.Unlock()
	return map[string]any{"config": desired, "appliedConfig": c, "effectiveMode": effective, "state": state, "attempt": attempt, "bind": s.bind, "port": s.port, "noticePort": s.noticePort, "live": live, "cacheEntries": n, "dropped": s.dropped.Load(), "policyHealthy": !s.failure.Load()}, nil
}
func (s *dnsResolver) diagnosticsLocked(probe bool) map[string]any {
	info := map[string]any{"uid": os.Geteuid(), "gid": os.Getegid(), "bind": s.bind, "checkedAt": time.Now().Unix()}
	if b, e := os.ReadFile("/proc/sys/net/ipv4/ip_unprivileged_port_start"); e == nil {
		info["unprivilegedPortStart"] = strings.TrimSpace(string(b))
	}
	if b, e := os.ReadFile("/proc/self/status"); e == nil {
		for _, l := range strings.Split(string(b), "\n") {
			for _, k := range []string{"CapEff", "CapPrm", "CapBnd", "NoNewPrivs"} {
				if strings.HasPrefix(l, k+":") {
					info[k] = strings.TrimSpace(strings.TrimPrefix(l, k+":"))
				}
			}
		}
	}
	ips := []string{}
	if addrs, e := net.InterfaceAddrs(); e == nil {
		for _, a := range addrs {
			ips = append(ips, a.String())
		}
	}
	info["addresses"] = ips
	out := []portDiagnostic{}
	ip, _ := netip.ParseAddr(s.bind)
	for _, p := range [][2]string{{"udp", s.port}, {"tcp", s.port}, {"tcp", s.noticePort}, {"udp", "1053"}, {"tcp", "1053"}, {"tcp", "8080"}} {
		d := portDiagnostic{Protocol: p[0], Port: p[1], Status: "not_tested"}
		owned := (p[1] == s.port || p[0] == "tcp" && p[1] == s.noticePort) && s.udp != nil
		if owned {
			d.Status = "reserved_by_service"
			if s.live.Load() && !s.failure.Load() {
				d.Status = "active"
			}
		} else if probe && privateDNSAddress(ip) {
			addr := net.JoinHostPort(s.bind, p[1])
			var e error
			if p[0] == "udp" {
				var l net.PacketConn
				l, e = dnsListenPacket("udp", addr)
				if e == nil {
					l.Close()
				}
			} else {
				var l net.Listener
				l, e = dnsListen("tcp", addr)
				if e == nil {
					l.Close()
				}
			}
			if e == nil {
				d.Status = "bind_ok"
			} else {
				d.Status = "failed"
				d.Code = dnsErrorCode(e)
				d.Error = e.Error()
			}
		}
		out = append(out, d)
	}
	info["ports"] = out
	info["portal"] = "authenticated_https_api_reached"
	return info
}
func (a *application) dnsDiagnostics(w http.ResponseWriter, r *http.Request) {
	s := a.resolver
	if s == nil {
		respond(w, 503, map[string]string{"error": "Servidor DNS indisponível."})
		return
	}
	var in struct {
		Action  string
		Confirm bool
	}
	if !dnsInput(w, r, &in) {
		return
	}
	if !in.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme o diagnóstico."})
		return
	}
	switch in.Action {
	case "retry":
		s.mu.Lock()
		c, _, e := s.desiredConfig()
		if e == nil {
			e = s.applyDesiredLocked(r.Context(), c, a.username(r))
		}
		s.mu.Unlock()
		if e != nil {
			respond(w, 400, map[string]string{"error": e.Error()})
			return
		}
	case "ports":
	case "upstreams":
		c, _, e := s.desiredConfig()
		if e != nil {
			dnsError(w)
			return
		}
		// Test only configured upstreams, with a fixed non-user query and bounded duration.
		ip, _ := netip.ParseAddr(s.bind)
		c, _, e = validateResolver(c, ip)
		if e != nil {
			respond(w, 400, map[string]string{"error": e.Error()})
			return
		}
		results := []map[string]any{}
		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()
		for _, addr := range c.Upstreams {
			q := new(dns.Msg)
			q.SetQuestion(".", dns.TypeNS)
			reply, latency, e := (&dns.Client{Net: "udp", Timeout: time.Second}).ExchangeContext(ctx, q, addr)
			ok := e == nil && reply != nil && reply.Rcode == dns.RcodeSuccess
			results = append(results, map[string]any{"upstream": addr, "ok": ok, "latencyMs": latency.Milliseconds()})
		}
		respond(w, 200, map[string]any{"upstreams": results})
		return
	default:
		respond(w, 400, map[string]string{"error": "Diagnóstico inválido."})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	status, e := s.statusLocked()
	if e != nil {
		dnsError(w)
		return
	}
	status["diagnostics"] = s.diagnosticsLocked(in.Action == "ports")
	respond(w, 200, status)
}
