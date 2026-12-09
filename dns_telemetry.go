package main

import (
	"context"
	"github.com/miekg/dns"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"
)

type dnsTelemetry struct {
	Received, Accepted, ACLRefused, Unavailable, Invalid, UpstreamRequests, UpstreamResponses, UpstreamTimeouts, UpstreamErrors, CacheHits, Allowed, Blocked, WouldBlock, Errors, Enqueued, Written, WriteFailures, PersistenceFailures, RateLimited atomic.Uint64
	LastReceived, LastResponse, LastWrite                                                                                                                                                                                                            atomic.Int64
	mu                                                                                                                                                                                                                                               sync.Mutex
	refused                                                                                                                                                                                                                                          []refusedDNS
}
type refusedDNS struct {
	IP, Protocol string
	At           int64
	Count        uint64
}

func (t *dnsTelemetry) refuse(addr net.Addr, ip netip.Addr) {
	t.ACLRefused.Add(1)
	if !ip.IsValid() {
		return
	}
	proto := "udp"
	if _, ok := addr.(*net.TCPAddr); ok {
		proto = "tcp"
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now().Unix()
	for i, r := range t.refused {
		if r.IP == ip.String() && r.Protocol == proto {
			r.At = now
			r.Count++
			t.refused[i] = r
			return
		}
	}
	if len(t.refused) >= 64 {
		old := 0
		for i, r := range t.refused {
			if r.At < t.refused[old].At {
				old = i
			}
		}
		t.refused[old] = refusedDNS{ip.String(), proto, now, 1}
		return
	}
	t.refused = append(t.refused, refusedDNS{ip.String(), proto, now, 1})
}
func (s *dnsResolver) telemetryData() map[string]any {
	t := &s.telemetry
	t.mu.Lock()
	recent := append([]refusedDNS{}, t.refused...)
	t.mu.Unlock()
	return map[string]any{"received": t.Received.Load(), "accepted": t.Accepted.Load(), "aclRefused": t.ACLRefused.Load(), "unavailable": t.Unavailable.Load(), "invalid": t.Invalid.Load(), "upstreamRequests": t.UpstreamRequests.Load(), "upstreamResponses": t.UpstreamResponses.Load(), "upstreamTimeouts": t.UpstreamTimeouts.Load(), "upstreamErrors": t.UpstreamErrors.Load(), "cacheHits": t.CacheHits.Load(), "allowed": t.Allowed.Load(), "blocked": t.Blocked.Load(), "wouldBlock": t.WouldBlock.Load(), "errors": t.Errors.Load(), "rateLimited": t.RateLimited.Load(), "enqueued": t.Enqueued.Load(), "written": t.Written.Load(), "writeFailures": t.WriteFailures.Load(), "persistenceFailures": t.PersistenceFailures.Load(), "dropped": s.dropped.Load(), "queue": len(s.events), "queueLimit": cap(s.events), "lastReceived": t.LastReceived.Load(), "lastResponse": t.LastResponse.Load(), "lastWrite": t.LastWrite.Load(), "refused": recent}
}
func (a *application) dnsTelemetryAPI(w http.ResponseWriter, r *http.Request) {
	s := a.resolver
	if s == nil {
		dnsError(w)
		return
	}
	if r.Method == "GET" {
		respond(w, 200, s.telemetryData())
		return
	}
	var in struct {
		Action, IP, Domain, Protocol, Type string
		Confirm                            bool
	}
	if !dnsInput(w, r, &in) {
		return
	}
	if !in.Confirm {
		respond(w, 400, map[string]string{"error": "Confirme o teste."})
		return
	}
	st := s.current.Load()
	if st == nil {
		respond(w, 409, map[string]string{"error": "Servidor DNS indisponível."})
		return
	}
	switch in.Action {
	case "acl":
		ip, e := netip.ParseAddr(in.IP)
		if e != nil {
			respond(w, 400, map[string]string{"error": "IP inválido."})
			return
		}
		respond(w, 200, map[string]any{"ip": ip.String(), "allowed": st.allowed(ip), "mode": st.Config.Mode, "acl": st.Config.ACL})
	case "query":
		name, e := normalizeDomain(in.Domain)
		qt, ok := dns.StringToType[in.Type]
		if e != nil || !ok || (in.Protocol != "udp" && in.Protocol != "tcp") || !(qt == dns.TypeA || qt == dns.TypeAAAA || qt == dns.TypeMX || qt == dns.TypeTXT || qt == dns.TypeHTTPS || qt == dns.TypeSRV || qt == dns.TypeCNAME || qt == dns.TypePTR) {
			respond(w, 400, map[string]string{"error": "Domínio, protocolo ou tipo inválido."})
			return
		}
		if !s.live.Load() {
			respond(w, 409, map[string]string{"error": "Servidor DNS inativo."})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		q := new(dns.Msg)
		q.SetQuestion(dns.Fqdn(name), qt)
		res, dt, e := (&dns.Client{Net: in.Protocol, Timeout: 5 * time.Second}).ExchangeContext(ctx, q, net.JoinHostPort(s.bind, s.port))
		if e != nil {
			respond(w, 502, map[string]string{"error": "Teste DNS local falhou."})
			return
		}
		records := []string{}
		for _, rr := range res.Answer {
			if len(records) >= 32 {
				break
			}
			records = append(records, rr.String())
		}
		// Actual query uses the container's own source, not an impersonated client.
		respond(w, 200, map[string]any{"rcode": dns.RcodeToString[res.Rcode], "records": records, "latencyMs": float64(dt) / float64(time.Millisecond), "domain": st.classify(name), "protocol": in.Protocol, "source": "container (consulta local; não comprova acesso de cliente externo)"})
	default:
		respond(w, 400, map[string]string{"error": "Ação inválida."})
	}
}

func (s *dnsResolver) trackUpstream(r *dns.Msg, e error) {
	if e == nil && r != nil {
		s.telemetry.UpstreamResponses.Add(1)
		return
	}
	s.telemetry.UpstreamErrors.Add(1)
	if n, ok := e.(net.Error); ok && n.Timeout() {
		s.telemetry.UpstreamTimeouts.Add(1)
	}
}

func (s *dnsResolver) earlyResponse(w dns.ResponseWriter, r *dns.Msg) {
	if w.WriteMsg(r) == nil {
		s.telemetry.LastResponse.Store(time.Now().Unix())
	} else {
		s.telemetry.WriteFailures.Add(1)
	}
}
