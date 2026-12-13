package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"jekitik/internal/ui"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/miekg/dns"
)

type dnsRoute struct {
	Zone    string
	Servers []string
}
type scopedDNSRule struct {
	CIDR     string
	Kind     string
	Target   string
	Decision string
}
type resolverConfig struct {
	Scheduled    []scheduledDNSRule
	Scoped       []scopedDNSRule
	Organization string
	NoticeTitle  string
	NoticeText   string
	Support      string
	Mode         string
	ACL          []string
	Upstreams    []string
	Routes       []dnsRoute
	Block        string
	Retention    int
}
type resolverState struct {
	Lists    *listIndex
	Location *time.Location
	Config   resolverConfig
	ACL      []netip.Prefix
	Rules    []dnsRule
}
type queryEvent struct {
	epoch                                                 uint64
	At                                                    int64
	Client, Domain, App, Category, Type, Decision, Policy string
	Rcode                                                 int
	Latency                                               int64
	Cached                                                bool
}
type cachedDNS struct {
	msg *dns.Msg
	at  time.Time
	ttl time.Duration
}
type dnsResolver struct {
	telemetry dnsTelemetry
	listIndex atomic.Pointer[listIndex]
	listsMu   sync.Mutex
	db        *sql.DB
	mu        sync.Mutex
	current   atomic.Pointer[resolverState]
	// Configuration and listener lifecycle are serialized by mu.
	bind             string
	port, noticePort string
	udp, tcp         *dns.Server
	notice           *http.Server
	cacheMu          sync.Mutex
	cache            map[string]cachedDNS
	slots            chan struct{}
	events           chan queryEvent
	dropped          atomic.Uint64
	live             atomic.Bool
	epoch            atomic.Uint64
	historyMu        sync.Mutex
	historyEpoch     atomic.Uint64
	failure          atomic.Bool
	rateMu           sync.Mutex
	rateSecond       int64
	rateCount        int
}

func defaultResolverConfig() resolverConfig {
	return resolverConfig{Mode: "disabled", ACL: []string{}, Upstreams: []string{}, Routes: []dnsRoute{}, Block: "nxdomain", Retention: 7, Scoped: []scopedDNSRule{}}
}
func readResolverConfig(db *sql.DB) (resolverConfig, error) {
	c := defaultResolverConfig()
	var raw string
	e := db.QueryRow("SELECT document FROM dns_service_config WHERE id=1").Scan(&raw)
	if errors.Is(e, sql.ErrNoRows) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	e = json.Unmarshal([]byte(raw), &c)
	return c, e
}
func privateDNSAddress(ip netip.Addr) bool {
	return ip.IsValid() && !ip.Is4In6() && (ip.IsPrivate() || ip.IsLoopback()) && !ip.IsUnspecified()
}
func validUpstream(s string, bind netip.Addr) (string, error) {
	host, port, e := net.SplitHostPort(strings.TrimSpace(s))
	if e != nil {
		return "", errors.New("use IP:porta (IPv6 entre colchetes)")
	}
	ip, e := netip.ParseAddr(host)
	p, pe := strconv.Atoi(port)
	if e != nil || pe != nil || p < 1 || p > 65535 || !ip.IsGlobalUnicast() && !ip.IsLoopback() || ip.IsUnspecified() || ip.Zone() != "" || ip.Unmap() == bind.Unmap() {
		return "", errors.New("encaminhador inválido ou circular")
	}
	return net.JoinHostPort(ip.Unmap().String(), strconv.Itoa(p)), nil
}
func validateResolver(c resolverConfig, bind netip.Addr) (resolverConfig, []netip.Prefix, error) {
	if c.Mode != "disabled" && c.Mode != "monitor" && c.Mode != "filter" {
		return c, nil, errors.New("modo DNS inválido")
	}
	if c.Block != "nxdomain" && c.Block != "refused" && c.Block != "notice" {
		return c, nil, errors.New("resposta de bloqueio inválida")
	}
	if c.Retention < 1 || c.Retention > 30 || len(c.ACL) > 32 || len(c.Upstreams) > 4 || len(c.Routes) > 16 || len(c.Scoped) > 64 || len(c.Organization) > 120 || len(c.NoticeTitle) > 120 || len(c.NoticeText) > 500 || len(c.Support) > 200 {
		return c, nil, errors.New("limites DNS inválidos")
	}
	if c.Mode != "disabled" && (!privateDNSAddress(bind) || len(c.ACL) == 0 || len(c.Upstreams) == 0) {
		return c, nil, errors.New("configure IP privado de escuta, redes permitidas e upstreams")
	}
	acl := []netip.Prefix{}
	for i, s := range c.ACL {
		p, e := netip.ParsePrefix(strings.TrimSpace(s))
		if e != nil || p.Addr().Is4In6() || !privateDNSAddress(p.Masked().Addr()) {
			return c, nil, errors.New("ACL precisa de CIDR privado explícito")
		}
		// Restrict every prefix to RFC1918/ULA or loopback, not just its first IP.
		ok := false
		for _, v := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7", "127.0.0.0/8", "::1/128"} {
			b := netip.MustParsePrefix(v)
			if b.Contains(p.Masked().Addr()) && p.Bits() >= b.Bits() {
				ok = true
			}
		}
		if !ok {
			return c, nil, errors.New("ACL fora de rede privada")
		}
		p = p.Masked()
		acl = append(acl, p)
		c.ACL[i] = p.String()
	}
	for i, s := range c.Upstreams {
		v, e := validUpstream(s, bind)
		if e != nil {
			return c, nil, e
		}
		c.Upstreams[i] = v
	}
	seen := map[string]bool{}
	for i, r := range c.Routes {
		zone, e := dnsQueryName(r.Zone)
		if e != nil || seen[zone] || len(r.Servers) == 0 || len(r.Servers) > 4 {
			return c, nil, errors.New("zona condicional inválida ou duplicada")
		}
		seen[zone] = true
		c.Routes[i].Zone = zone
		for j, s := range r.Servers {
			v, e := validUpstream(s, bind)
			if e != nil {
				return c, nil, e
			}
			c.Routes[i].Servers[j] = v
		}
	}
	seenScopes := map[string]bool{}
	for i, r := range c.Scoped {
		p, e := netip.ParsePrefix(strings.TrimSpace(r.CIDR))
		if e != nil || p.Addr().Is4In6() {
			return c, nil, errors.New("escopo de política inválido")
		}
		p = p.Masked()
		allowed := false
		for _, a := range acl {
			if a.Contains(p.Addr()) && p.Bits() >= a.Bits() {
				allowed = true
			}
		}
		if !allowed {
			return c, nil, errors.New("escopo fora das redes autorizadas")
		}
		rule, e := validRule(dnsRule{Kind: r.Kind, Target: r.Target, Decision: r.Decision})
		if e != nil || rule.Decision == "delete" {
			return c, nil, errors.New("regra de escopo inválida")
		}
		key := p.String() + "|" + rule.Kind + "|" + rule.Target
		if seenScopes[key] {
			return c, nil, errors.New("regra de escopo duplicada")
		}
		seenScopes[key] = true
		c.Scoped[i] = scopedDNSRule{p.String(), rule.Kind, rule.Target, rule.Decision}
	}
	c, e := validateScheduled(c, acl)
	return c, acl, e
}
func dnsQueryName(s string) (string, error) {
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	if len(s) == 0 || len(s) > 253 {
		return "", errors.New("nome DNS inválido")
	}
	for _, p := range strings.Split(s, ".") {
		if len(p) == 0 || len(p) > 63 {
			return "", errors.New("rótulo inválido")
		}
		for _, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return "", errors.New("nome DNS não suportado")
			}
		}
	}
	return s, nil
}
func newDNSResolver(db *sql.DB, bind, port, noticePort string) *dnsResolver {
	return &dnsResolver{db: db, bind: bind, port: port, noticePort: noticePort, cache: map[string]cachedDNS{}, slots: make(chan struct{}, 32), events: make(chan queryEvent, 512)}
}
func (s *dnsResolver) load(ctx context.Context) error {
	c, e := readResolverConfig(s.db)
	if e != nil {
		return e
	}
	e = s.configure(ctx, c, false)
	for _, delay := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second} {
		if !errors.Is(e, syscall.EADDRNOTAVAIL) {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		e = s.configure(ctx, c, false)
	}
	if e == nil && c.Mode != "disabled" {
		desired, _, err := s.desiredConfig()
		if err == nil {
			d, _ := json.Marshal(desired)
			a, _ := json.Marshal(c)
			if string(d) == string(a) {
				_ = s.recordAttempt(ctx, nil)
			}
		}
	}
	if e != nil {
		// Preserve a pending desired configuration and its original error.
		desired, attempt, err := s.desiredConfig()
		if err == nil && desired.Mode == c.Mode && attempt.Code != "pending" && attempt.Error == "" && c.Mode != "disabled" {
			var raw string
			if s.db.QueryRow("SELECT document FROM dns_service_desired WHERE id=1").Scan(&raw) == nil {
				d, _ := json.Marshal(desired)
				a, _ := json.Marshal(c)
				if string(d) == string(a) {
					_ = s.recordAttempt(ctx, e)
				}
			} else if s.saveDesired(ctx, c, "startup") == nil {
				_ = s.recordAttempt(ctx, e)
			}
		}

		s.current.Store(&resolverState{Config: c})
		s.failure.Store(true)
	}
	return e
}
func (s *dnsResolver) configure(ctx context.Context, c resolverConfig, persist bool, actors ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.configureLocked(ctx, c, persist, actors...)
}
func (s *dnsResolver) configureLocked(ctx context.Context, c resolverConfig, persist bool, actors ...string) error {
	ip, _ := netip.ParseAddr(s.bind)
	c, acl, e := validateResolver(c, ip)
	if e != nil {
		return e
	}
	old := s.current.Load()
	if persist && c.Mode == "filter" && (old == nil || old.Config.Mode == "disabled") {
		return errors.New("valide primeiro o modo monitoramento")
	}
	rules, e := getDNSRules(ctx, s.db)
	if e != nil {
		return e
	}
	idx, e := s.indexLocked(ctx)
	if e != nil {
		return e
	}
	started := false
	if c.Mode != "disabled" && s.udp != nil && !s.live.Load() {
		s.stop()
	}
	if c.Mode != "disabled" && s.udp == nil {
		if e = s.start(); e != nil {
			return e
		}
		started = true
	}
	if persist {
		raw, _ := json.Marshal(c)
		prior, _ := json.Marshal(defaultResolverConfig())
		if old != nil {
			prior, _ = json.Marshal(old.Config)
		}
		actor := "local-test"
		if len(actors) > 0 {
			actor = actors[0]
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err == nil {
			_, err = tx.ExecContext(ctx, "INSERT INTO dns_service_config(id,document) VALUES(1,?) ON CONFLICT(id) DO UPDATE SET document=excluded.document", string(raw))
			if err == nil {
				_, err = tx.ExecContext(ctx, "INSERT INTO dns_service_audit(at,actor,prior,desired) VALUES(?,?,?,?)", time.Now().Unix(), actor, string(prior), string(raw))
			}
			if err == nil {
				_, err = tx.ExecContext(ctx, "DELETE FROM dns_service_audit WHERE id NOT IN (SELECT id FROM dns_service_audit ORDER BY id DESC LIMIT 100)")
			}
			if err == nil {
				err = tx.Commit()
			}
			if err != nil {
				_ = tx.Rollback()
			}
		}
		if err != nil {
			if started {
				s.stop()
			}
			return errors.New("não foi possível gravar configuração DNS")
		}
	}
	loc, _ := time.LoadLocation(config("JEKITIK_TIMEZONE", "America/Sao_Paulo"))
	s.current.Store(&resolverState{Config: c, ACL: acl, Rules: rules, Location: loc, Lists: idx})
	s.failure.Store(false)
	s.cacheMu.Lock()
	s.cache = map[string]cachedDNS{}
	s.cacheMu.Unlock()
	if c.Mode == "disabled" {
		s.stop()
	}
	return nil
}
func (s *dnsResolver) refreshRules(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.refreshRulesLocked(ctx)
}
func (s *dnsResolver) refreshRulesLocked(ctx context.Context) error {
	old := s.current.Load()
	if old == nil {
		return nil
	}
	rules, e := getDNSRules(ctx, s.db)
	if e != nil {
		s.failure.Store(true)
		return e
	}
	s.current.Store(&resolverState{Config: old.Config, ACL: old.ACL, Rules: rules, Location: old.Location, Lists: old.Lists})
	s.failure.Store(false)
	return nil
}
func (s *dnsResolver) start() error {
	addr := net.JoinHostPort(s.bind, s.port)
	u, e := dnsListenPacket("udp", addr)
	if e != nil {
		return fmt.Errorf("UDP DNS %s: %w", addr, e)
	}
	t, e := dnsListen("tcp", addr)
	if e != nil {
		u.Close()
		return fmt.Errorf("TCP DNS %s: %w", addr, e)
	}
	h, e := dnsListen("tcp", net.JoinHostPort(s.bind, s.noticePort))
	if e != nil {
		u.Close()
		t.Close()
		return fmt.Errorf("HTTP aviso %s: %w", net.JoinHostPort(s.bind, s.noticePort), e)
	}
	// Bound DNS and HTTP TCP connections and wait for DNS servers to enter serving state.
	readyUDP, readyTCP := make(chan struct{}), make(chan struct{})
	s.udp = &dns.Server{PacketConn: u, Handler: s, UDPSize: 1232, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, NotifyStartedFunc: func() { close(readyUDP) }}
	s.tcp = &dns.Server{Listener: newBoundedListener(t, 32), Handler: s, ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, MaxTCPQueries: 16, IdleTimeout: func() time.Duration { return 3 * time.Second }, NotifyStartedFunc: func() { close(readyTCP) }}
	s.notice = &http.Server{Handler: http.HandlerFunc(s.blockPage), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 5 * time.Second, MaxHeaderBytes: 8192}
	generation := s.epoch.Add(1)
	udp, tcp, notice := s.udp, s.tcp, s.notice
	failed := make(chan struct{}, 3)
	fail := func() {
		if s.epoch.Load() == generation {
			s.live.Store(false)
		}
		failed <- struct{}{}
	}
	s.live.Store(true)
	go func() {
		if e := udp.ActivateAndServe(); e != nil {
			fail()
		}
	}()
	go func() {
		if e := tcp.ActivateAndServe(); e != nil {
			fail()
		}
	}()
	go func() {
		if e := notice.Serve(newBoundedListener(h, 32)); e != nil && !errors.Is(e, http.ErrServerClosed) {
			fail()
		}
	}()
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	for _, ready := range []chan struct{}{readyUDP, readyTCP} {
		select {
		case <-ready:
		case <-failed:
			s.stop()
			return errors.New("listener DNS indisponível")
		case <-timeout.C:
			s.stop()
			return errors.New("listener DNS não iniciou")
		}
	}
	if !s.live.Load() {
		s.stop()
		return errors.New("listener DNS indisponível")
	}
	return nil
}
func (s *dnsResolver) stop() {
	s.epoch.Add(1)
	s.live.Store(false)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if s.udp != nil {
		_ = s.udp.ShutdownContext(ctx)
		_ = s.udp.PacketConn.Close()
		s.udp = nil
	}
	if s.tcp != nil {
		_ = s.tcp.ShutdownContext(ctx)
		_ = s.tcp.Listener.Close()
		s.tcp = nil
	}
	if s.notice != nil {
		_ = s.notice.Close()
		s.notice = nil
	}
}
func (s *dnsResolver) close() { s.mu.Lock(); defer s.mu.Unlock(); s.stop() }
func peerIP(addr net.Addr) netip.Addr {
	if addr == nil {
		return netip.Addr{}
	}
	h, _, e := net.SplitHostPort(addr.String())
	if e != nil {
		return netip.Addr{}
	}
	ip, _ := netip.ParseAddr(h)
	return ip.Unmap()
}
func (s *resolverState) allowed(ip netip.Addr) bool {
	if s == nil || s.Config.Mode == "disabled" || !ip.IsValid() {
		return false
	}
	for _, p := range s.ACL {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}
func (s *resolverState) servers(name string) []string {
	best := 0
	servers := s.Config.Upstreams
	for _, r := range s.Config.Routes {
		if len(r.Zone) > best && domainWithin(name, r.Zone) {
			best = len(r.Zone)
			servers = r.Servers
		}
	}
	return servers
}
func (s *resolverState) decision(name string, peers ...netip.Addr) (bool, string) {
	if s.Config.Mode != "filter" {
		return false, ""
	}
	var ip netip.Addr
	if len(peers) > 0 {
		ip = peers[0]
	}
	return s.policy(name, ip, time.Now())
}
func dnsReply(q *dns.Msg, rcode int) *dns.Msg {
	r := new(dns.Msg)
	r.SetRcode(q, rcode)
	r.RecursionAvailable = true
	r.Authoritative = false
	r.AuthenticatedData = false
	return r
}
func (s *dnsResolver) blocked(q *dns.Msg, st *resolverState) *dns.Msg {
	switch st.Config.Block {
	case "refused":
		return dnsReply(q, dns.RcodeRefused)
	case "notice":
		r := dnsReply(q, dns.RcodeSuccess)
		ip, _ := netip.ParseAddr(s.bind)
		h := dns.RR_Header{Name: q.Question[0].Name, Class: dns.ClassINET, Ttl: 5}
		if q.Question[0].Qtype == dns.TypeA && ip.Is4() {
			h.Rrtype = dns.TypeA
			r.Answer = []dns.RR{&dns.A{Hdr: h, A: net.IP(ip.AsSlice())}}
		}
		if q.Question[0].Qtype == dns.TypeAAAA && ip.Is6() {
			h.Rrtype = dns.TypeAAAA
			r.Answer = []dns.RR{&dns.AAAA{Hdr: h, AAAA: net.IP(ip.AsSlice())}}
		}
		// NODATA for all other types, including HTTPS/SVCB/CNAME.
		return r
	default:
		return dnsReply(q, dns.RcodeNameError)
	}
}
func aliasBlocked(st *resolverState, r *dns.Msg, peers ...netip.Addr) (bool, string) {
	for _, section := range [][]dns.RR{r.Answer, r.Ns, r.Extra} {
		for _, rr := range section {
			names := []string{rr.Header().Name}
			switch x := rr.(type) {
			case *dns.CNAME:
				names = append(names, x.Target)
			case *dns.DNAME:
				names = append(names, x.Target)
			case *dns.SVCB:
				names = append(names, x.Target)
			case *dns.HTTPS:
				names = append(names, x.Target)
			}
			for _, n := range names {
				if name, e := dnsQueryName(n); e == nil {
					var ip netip.Addr
					if len(peers) > 0 {
						ip = peers[0]
					}
					if blocked, p := st.policy(name, ip, time.Now()); blocked {
						return true, p
					}
				}
			}
		}
	}
	return false, ""
}
func (s *dnsResolver) cacheGet(key string) (*dns.Msg, bool) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	c, ok := s.cache[key]
	if !ok {
		return nil, false
	}
	age := time.Since(c.at)
	if age >= c.ttl {
		delete(s.cache, key)
		return nil, false
	}
	r := c.msg.Copy()
	elapsed := uint32(age / time.Second)
	for _, section := range [][]dns.RR{r.Answer, r.Ns, r.Extra} {
		for _, rr := range section {
			if rr.Header().Rrtype != dns.TypeOPT {
				if rr.Header().Ttl > elapsed {
					rr.Header().Ttl -= elapsed
				} else {
					rr.Header().Ttl = 0
				}
			}
		}
	}
	return r, true
}
func (s *dnsResolver) cachePut(key string, r *dns.Msg) {
	if r.Rcode != dns.RcodeSuccess || len(r.Answer) == 0 || r.Truncated || r.Len() > 4096 {
		return
	}
	ttl := uint32(300)
	for _, section := range [][]dns.RR{r.Answer, r.Ns, r.Extra} {
		for _, rr := range section {
			if rr.Header().Rrtype != dns.TypeOPT && rr.Header().Ttl < ttl {
				ttl = rr.Header().Ttl
			}
		}
	}
	if ttl == 0 {
		return
	}
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if len(s.cache) >= 512 {
		for k := range s.cache {
			delete(s.cache, k)
			break
		}
	}
	s.cache[key] = cachedDNS{r.Copy(), time.Now(), time.Duration(ttl) * time.Second}
}
func (s *dnsResolver) resolve(ctx context.Context, st *resolverState, q *dns.Msg, name string) (*dns.Msg, bool) {
	// Build a clean upstream request; never forward client ECS, cookies, TSIG or other EDNS options.
	req := new(dns.Msg)
	req.SetQuestion(dns.Fqdn(name), q.Question[0].Qtype)
	req.CheckingDisabled = q.CheckingDisabled
	do := q.IsEdns0() != nil && q.IsEdns0().Do()
	req.SetEdns0(1232, do)
	servers := st.servers(name)
	key := fmt.Sprintf("%s/%d/%t/%t/%s", name, q.Question[0].Qtype, do, q.CheckingDisabled, strings.Join(servers, ","))
	if r, ok := s.cacheGet(key); ok {
		s.telemetry.CacheHits.Add(1)
		return r, true
	}
	for _, addr := range servers {
		c := &dns.Client{Net: "udp", Timeout: 2 * time.Second, UDPSize: 1232}
		s.telemetry.UpstreamRequests.Add(1)
		r, _, e := c.ExchangeContext(ctx, req, addr)
		s.trackUpstream(r, e)
		if e == nil && r != nil && r.Truncated {
			c.Net = "tcp"
			s.telemetry.UpstreamRequests.Add(1)
			r, _, e = c.ExchangeContext(ctx, req, addr)
			s.trackUpstream(r, e)
		}
		if e != nil || r == nil || !r.Response || r.Truncated || len(r.Question) != 1 || !strings.EqualFold(r.Question[0].Name, req.Question[0].Name) || r.Question[0].Qtype != req.Question[0].Qtype || r.Question[0].Qclass != dns.ClassINET || r.Rcode == dns.RcodeServerFailure || r.Rcode == dns.RcodeRefused {
			continue
		}
		// Do not assert local DNSSEC validation. Strip upstream OPT/EDNS options.
		r.AuthenticatedData = false
		extra := r.Extra[:0]
		for _, rr := range r.Extra {
			if rr.Header().Rrtype != dns.TypeOPT {
				extra = append(extra, rr)
			}
		}
		r.Extra = extra
		s.cachePut(key, r)
		return r, false
	}
	return dnsReply(q, dns.RcodeServerFailure), false
}
func (s *dnsResolver) ServeDNS(w dns.ResponseWriter, q *dns.Msg) {
	start := time.Now()
	s.telemetry.Received.Add(1)
	s.telemetry.LastReceived.Store(start.Unix())
	st := s.current.Load()
	ip := peerIP(w.RemoteAddr())
	if !s.live.Load() || st == nil || !st.allowed(ip) {
		if !s.live.Load() || st == nil {
			s.telemetry.Unavailable.Add(1)
		} else {
			s.telemetry.refuse(w.RemoteAddr(), ip)
		}
		r := dnsReply(q, dns.RcodeRefused)
		r.RecursionAvailable = false
		s.earlyResponse(w, r)
		return
	}
	s.telemetry.Accepted.Add(1)
	if q.Response || q.Opcode != dns.OpcodeQuery || len(q.Question) != 1 || q.Question[0].Qclass != dns.ClassINET || q.Question[0].Qtype == dns.TypeANY || q.Question[0].Qtype == dns.TypeAXFR || q.Question[0].Qtype == dns.TypeIXFR || q.IsTsig() != nil {
		s.telemetry.Invalid.Add(1)
		s.earlyResponse(w, dnsReply(q, dns.RcodeRefused))
		return
	}
	s.rateMu.Lock()
	now := start.Unix()
	if s.rateSecond != now {
		s.rateSecond = now
		s.rateCount = 0
	}
	s.rateCount++
	limited := s.rateCount > 500
	s.rateMu.Unlock()
	if limited {
		s.telemetry.RateLimited.Add(1)
		s.dropped.Add(1)
		s.earlyResponse(w, dnsReply(q, dns.RcodeServerFailure))
		return
	}
	name, e := dnsQueryName(q.Question[0].Name)
	if e != nil {
		s.telemetry.Invalid.Add(1)
		s.earlyResponse(w, dnsReply(q, dns.RcodeFormatError))
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		s.earlyResponse(w, dnsReply(q, dns.RcodeServerFailure))
		s.dropped.Add(1)
		s.telemetry.RateLimited.Add(1)
		return
	}
	d := st.classify(name)
	ev := queryEvent{epoch: s.historyEpoch.Load(), At: start.Unix(), Client: ip.String(), Domain: name, App: d.App, Category: d.Category, Type: dns.TypeToString[q.Question[0].Qtype], Decision: "allow"}
	var r *dns.Msg
	if s.failure.Load() {
		r = dnsReply(q, dns.RcodeServerFailure)
		ev.Decision = "error"
	} else if b, p := st.decision(name, ip); b {
		r = s.blocked(q, st)
		ev.Decision = "block"
		ev.Policy = p
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		r, ev.Cached = s.resolve(ctx, st, q, name)
		cancel()
		// Re-evaluate the current policy before replying, including aliases and cache hits.
		st = s.current.Load()
		if st == nil || !st.allowed(ip) || s.failure.Load() {
			r = dnsReply(q, dns.RcodeRefused)
			ev.Decision = "error"
		} else if b, p := st.decision(name, ip); b {
			r = s.blocked(q, st)
			ev.Decision = "block"
			ev.Policy = p
		} else if b, p := aliasBlocked(st, r, ip); b && st.Config.Mode == "filter" {
			r = s.blocked(q, st)
			ev.Decision = "block"
			ev.Policy = p
		}
		if st.Config.Mode == "monitor" && ev.Decision == "allow" {
			b, p := st.policy(name, ip, start)
			if !b {
				b, p = aliasBlocked(st, r, ip)
			}
			if b {
				ev.Decision = "would_block"
				ev.Policy = p
			}
		}
	}
	if st != nil {
		d = st.classify(name)
		ev.App = d.App
		ev.Category = d.Category
		for _, c := range dnsCategories {
			if strings.HasSuffix(ev.Policy, "category:"+c) {
				ev.Category = c
				break
			}
		}
	}
	if r.Rcode == dns.RcodeServerFailure {
		ev.Decision = "error"
	}
	r.Id = q.Id
	r.Question = q.Question
	r.RecursionDesired = q.RecursionDesired
	r.AuthenticatedData = false
	r.Authoritative = false
	r.RecursionAvailable = true
	if opt := q.IsEdns0(); opt != nil {
		size := opt.UDPSize()
		if size < 512 {
			size = 512
		}
		if size > 1232 {
			size = 1232
		}
		r.SetEdns0(size, opt.Do())
	}
	// Bound UDP responses; TCP can retrieve the complete answer.
	if _, ok := w.RemoteAddr().(*net.UDPAddr); ok {
		size := 512
		if opt := q.IsEdns0(); opt != nil {
			size = int(opt.UDPSize())
			if size < 512 {
				size = 512
			}
			if size > 1232 {
				size = 1232
			}
		}
		r.Truncate(size)
	}
	if bind, err := netip.ParseAddr(s.bind); err == nil && ip == bind {
		ev.Policy = "origem-local:" + ev.Policy
	}
	ev.Rcode = r.Rcode
	ev.Latency = time.Since(start).Milliseconds()
	if e := w.WriteMsg(r); e != nil {
		ev.Decision = "error"
		s.telemetry.WriteFailures.Add(1)
	} else {
		s.telemetry.LastResponse.Store(time.Now().Unix())
	}
	switch ev.Decision {
	case "allow":
		s.telemetry.Allowed.Add(1)
	case "would_block":
		s.telemetry.WouldBlock.Add(1)
		s.telemetry.Allowed.Add(1)
	case "block":
		s.telemetry.Blocked.Add(1)
	default:
		s.telemetry.Errors.Add(1)
	}
	select {
	case s.events <- ev:
		s.telemetry.Enqueued.Add(1)
	default:
		s.dropped.Add(1)
	}
}
func (s *dnsResolver) eventWorker(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	cleanup := time.NewTicker(time.Minute)
	defer cleanup.Stop()
	batch := make([]queryEvent, 0, 128)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		s.historyMu.Lock()
		defer s.historyMu.Unlock()
		active := batch[:0]
		epoch := s.historyEpoch.Load()
		for _, v := range batch {
			if v.epoch == epoch {
				active = append(active, v)
			}
		}
		batch = active
		if len(batch) == 0 {
			return
		}
		tx, e := s.db.BeginTx(ctx, nil)
		if e != nil {
			s.telemetry.PersistenceFailures.Add(1)
			s.dropped.Add(uint64(len(batch)))
			batch = batch[:0]
			return
		}
		for _, v := range batch {
			if _, e = tx.ExecContext(ctx, "INSERT INTO dns_query_events(at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached) VALUES(?,?,?,?,?,?,?,?,?,?,?)", v.At, v.Client, v.Domain, v.App, v.Category, v.Type, v.Decision, v.Policy, v.Rcode, v.Latency, v.Cached); e != nil {
				break
			}
		}
		if e == nil {
			_, e = tx.ExecContext(ctx, "DELETE FROM dns_query_events WHERE id <= (SELECT COALESCE(MAX(id),0)-20000 FROM dns_query_events)")
		}
		if e == nil {
			e = tx.Commit()
		}
		if e != nil {
			_ = tx.Rollback()
			s.telemetry.PersistenceFailures.Add(1)
			s.dropped.Add(uint64(len(batch)))
		} else {
			s.telemetry.Written.Add(uint64(len(batch)))
			s.telemetry.LastWrite.Store(time.Now().Unix())
		}
		batch = batch[:0]
	}
	for {
		select {
		case <-ctx.Done():
			return
		case v := <-s.events:
			batch = append(batch, v)
			if len(batch) >= 128 {
				flush()
			}
		case <-tick.C:
			flush()
		case <-cleanup.C:
			st := s.current.Load()
			if st != nil {
				_, _ = s.db.ExecContext(ctx, "DELETE FROM dns_query_events WHERE at < ?", time.Now().Add(-time.Duration(st.Config.Retention)*24*time.Hour).Unix())
			}
		}
	}
}

var noticeTemplate = template.Must(template.New("notice").Parse(`<!doctype html><html lang="{{.Language}}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>JekiTik — {{.Title}}</title><style>body{font-family:system-ui,sans-serif;background:#f1f5f9;color:#172554;margin:0;padding:32px 16px}main{max-width:540px;margin:8vh auto;background:white;border:1px solid #dbe4ef;border-radius:18px;padding:32px;text-align:center}h1{color:#b91c1c;font-size:2rem}h2{font-size:1.15rem}p{line-height:1.6;overflow-wrap:anywhere}footer{color:#64748b;font-size:.85rem}svg{width:64px;height:64px}</style></head><body><main><img src="/jekitik-logo.png" alt="JekiTik" width="180" style="max-width:100%;height:auto"><h2>{{.Organization}}</h2><svg viewBox="0 0 64 64" fill="none" stroke="#b91c1c" stroke-width="4"><path d="M32 4L56 13V30C56 44 45 55 32 60C19 55 8 44 8 30V13Z"/><path d="M20 20L44 44M44 20L20 44"/></svg><h1>{{.Title}}</h1><p>{{.Text}}</p>{{if .Domain}}<p><strong>{{.DomainLabel}}</strong> {{.Domain}}<br><strong>{{.CategoryLabel}}</strong> {{.Category}}{{if .App}}<br><strong>{{.AppLabel}}</strong> {{.App}}{{end}}</p>{{end}}<p>{{.Contact}}</p>{{if .Support}}<p>{{.Support}}</p>{{end}}<footer>{{.Footer}}</footer></main></body></html>`))

// blockedNoticeHost matches an actually blocked DNS host, never the administrative
// certificate identity. It is only consulted after the existing TLS handshake;
// it does not intercept HTTPS or bypass certificate validation.
func (s *dnsResolver) blockedNoticeHost(r *http.Request) bool {
	st := s.current.Load()
	if st == nil || st.Config.Mode != "filter" || st.Config.Block != "notice" {
		return false
	}
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip, _ := netip.ParseAddr(h)
	if !st.allowed(ip.Unmap()) {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	name, err := normalizeDomain(host)
	if err != nil {
		return false
	}
	blocked, _ := st.decision(name, ip.Unmap())
	return blocked
}

type noticeCopy struct{ Language, Title, Text, DomainLabel, CategoryLabel, AppLabel, Contact, Footer string }

func noticeLanguage(header string) noticeCopy {
	lang := "pt-BR"
	best := -1.0
	for _, part := range strings.Split(header, ",") {
		fields := strings.Split(part, ";")
		tag := strings.ToLower(strings.TrimSpace(fields[0]))
		q := 1.0
		for _, parameter := range fields[1:] {
			if v, ok := strings.CutPrefix(strings.TrimSpace(parameter), "q="); ok {
				n, err := strconv.ParseFloat(v, 64)
				if err != nil || n < 0 || n > 1 {
					q = 0
				} else {
					q = n
				}
			}
		}
		if q <= 0 || q <= best {
			continue
		}
		base := strings.Split(tag, "-")[0]
		switch base {
		case "pt":
			lang = "pt-BR"
		case "en", "es":
			lang = base
		default:
			continue
		}
		best = q
	}
	switch lang {
	case "en":
		return noticeCopy{"en", "Access blocked", "Access to this site has been restricted by your network security policy.", "Requested domain:", "Category:", "Application:", "Contact your administrator if you need access to this content.", "Protected by JekiTik — Smart Network Control"}
	case "es":
		return noticeCopy{"es", "Acceso bloqueado", "El acceso a este sitio está restringido por la política de seguridad de su red.", "Dominio solicitado:", "Categoría:", "Aplicación:", "Contacte con el administrador si necesita acceder a este contenido.", "Protegido por JekiTik — Smart Network Control"}
	default:
		return noticeCopy{"pt-BR", "Acesso bloqueado", "O acesso a este site foi restringido pela política de segurança da sua rede.", "Domínio solicitado:", "Categoria:", "Aplicativo:", "Caso necessite acessar este conteúdo, entre em contato com o administrador.", "Protegido por JekiTik — Smart Network Control"}
	}
}

var noticeCategories = map[string][2]string{
	"Redes sociais":            {"Social networks", "Redes sociales"},
	"Streaming de vídeo":       {"Video streaming", "Streaming de vídeo"},
	"Streaming de música":      {"Music streaming", "Streaming de música"},
	"Mensageria":               {"Messaging", "Mensajería"},
	"Jogos":                    {"Games", "Juegos"},
	"Inteligência artificial":  {"Artificial intelligence", "Inteligencia artificial"},
	"Educação":                 {"Education", "Educación"},
	"Produtividade":            {"Productivity", "Productividad"},
	"Comércio eletrônico":      {"E-commerce", "Comercio electrónico"},
	"Notícias":                 {"News", "Noticias"},
	"Serviços financeiros":     {"Financial services", "Servicios financieros"},
	"Publicidade":              {"Advertising", "Publicidad"},
	"Rastreamento":             {"Tracking", "Rastreo"},
	"Conteúdo adulto":          {"Adult content", "Contenido adulto"},
	"Apostas e jogos de azar":  {"Gambling", "Apuestas y juegos de azar"},
	"Malware":                  {"Malware", "Malware"},
	"Phishing":                 {"Phishing", "Phishing"},
	"Serviços de anonimização": {"Anonymization services", "Servicios de anonimización"},
	"VPN e Proxy":              {"VPN and proxy", "VPN y proxy"},
	"Armazenamento em nuvem":   {"Cloud storage", "Almacenamiento en la nube"},
	"Atualizações de sistemas": {"System updates", "Actualizaciones de sistemas"},
	"Serviços essenciais":      {"Essential services", "Servicios esenciales"},
	"Webmail":                  {"Webmail", "Webmail"},
	"Downloads e compartilhamento de arquivos": {"Downloads and file sharing", "Descargas e intercambio de archivos"},
	"Torrent e P2P":             {"Torrent and P2P", "Torrent y P2P"},
	"DNS criptografado":         {"Encrypted DNS", "DNS cifrado"},
	"Mineração de criptomoedas": {"Cryptocurrency mining", "Minería de criptomonedas"},
	"Não classificados":         {"Unclassified", "Sin clasificar"},
}

func (s *dnsResolver) blockPage(w http.ResponseWriter, r *http.Request) {
	st := s.current.Load()
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip, _ := netip.ParseAddr(h)
	if !st.allowed(ip.Unmap()) || st.Config.Mode != "filter" || st.Config.Block != "notice" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	if r.URL.Path == "/jekitik-logo.png" {
		matches, _ := fs.Glob(ui.Files(), "assets/jekitik-logo-*.png")
		if len(matches) != 1 {
			http.NotFound(w, r)
			return
		}
		data, e := fs.ReadFile(ui.Files(), matches[0])
		if e != nil || len(data) > 2<<20 {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == "GET" {
			_, _ = w.Write(data)
		}
		return
	}
	host := r.Host
	if h, _, e := net.SplitHostPort(host); e == nil {
		host = h
	}
	d := dnsDomain{}
	if name, e := dnsQueryName(host); e == nil {
		if b, policy := st.decision(name, ip.Unmap()); b {
			d = st.classify(name)
			for _, c := range dnsCategories {
				if strings.HasSuffix(policy, "category:"+c) {
					d.Category = c
					break
				}
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(http.StatusForbidden)
	if r.Method == "GET" {
		copy := noticeLanguage(r.Header.Get("Accept-Language"))
		if st.Config.NoticeTitle != "" {
			copy.Title = st.Config.NoticeTitle
		}
		if st.Config.NoticeText != "" {
			copy.Text = st.Config.NoticeText
		}
		if translated, ok := noticeCategories[d.Category]; ok {
			if copy.Language == "en" {
				d.Category = translated[0]
			} else if copy.Language == "es" {
				d.Category = translated[1]
			}
		}
		_ = noticeTemplate.Execute(w, struct {
			dnsDomain
			noticeCopy
			Organization, Support string
		}{d, copy, st.Config.Organization, st.Config.Support})
	}
}
func (a *application) dnsService(w http.ResponseWriter, r *http.Request) {
	s := a.resolver
	if s == nil {
		respond(w, 503, map[string]string{"error": "Servidor DNS indisponível."})
		return
	}
	if r.Method == "POST" {
		var in struct {
			Config  resolverConfig
			Confirm bool
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&in) != nil || decoder.Decode(new(any)) != io.EOF {
			respond(w, 400, map[string]string{"error": "Configuração DNS inválida."})
			return
		}
		if !in.Confirm {
			respond(w, 400, map[string]string{"error": "Confirme a alteração do serviço DNS."})
			return
		}
		if e := s.applyDesired(r.Context(), in.Config, a.username(r)); e != nil {
			respond(w, 400, map[string]string{"error": e.Error()})
			return
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	status, e := s.statusLocked()
	if e != nil {
		dnsError(w)
		return
	}
	respond(w, 200, status)
}
func (a *application) dnsEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var in struct{ Confirm bool }
		if !dnsInput(w, r, &in) {
			return
		}
		if !in.Confirm {
			respond(w, 400, map[string]string{"error": "Confirme a exclusão."})
			return
		}
		if a.resolver != nil {
			a.resolver.historyMu.Lock()
			defer a.resolver.historyMu.Unlock()
			a.resolver.historyEpoch.Add(1)
		}
		if _, e := a.db.ExecContext(r.Context(), "DELETE FROM dns_query_events"); e != nil {
			dnsError(w)
			return
		}
	}
	rows, e := a.db.QueryContext(r.Context(), "SELECT at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached FROM dns_query_events ORDER BY id DESC LIMIT 200")
	if e != nil {
		dnsError(w)
		return
	}
	events := []queryEvent{}
	for rows.Next() {
		var v queryEvent
		if rows.Scan(&v.At, &v.Client, &v.Domain, &v.App, &v.Category, &v.Type, &v.Decision, &v.Policy, &v.Rcode, &v.Latency, &v.Cached) != nil {
			rows.Close()
			dnsError(w)
			return
		}
		events = append(events, v)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		dnsError(w)
		return
	}
	var total, allowed, blocked, failed, clients, domains, cached, wouldBlock int64
	var latency float64
	e = a.db.QueryRowContext(r.Context(), "SELECT count(*),COALESCE(sum(decision IN ('allow','would_block')),0),COALESCE(sum(decision='block'),0),COALESCE(sum(decision='error'),0),count(DISTINCT client),count(DISTINCT domain),COALESCE(sum(cached),0),COALESCE(avg(latency),0),COALESCE(sum(decision='would_block'),0) FROM dns_query_events").Scan(&total, &allowed, &blocked, &failed, &clients, &domains, &cached, &latency, &wouldBlock)
	if e != nil {
		dnsError(w)
		return
	}
	respond(w, 200, map[string]any{"events": events, "total": total, "allowed": allowed, "blocked": blocked, "failed": failed, "clients": clients, "domains": domains, "cached": cached, "latency": latency, "wouldBlock": wouldBlock})
}
func configuredDNSBind() string {
	if v := os.Getenv("JEKITIK_DNS_BIND"); v != "" {
		return v
	}
	return os.Getenv("JEKITIK_TLS_HOST")
}

type boundedListener struct {
	net.Listener
	slots chan struct{}
}
type boundedConn struct {
	net.Conn
	release func()
	once    sync.Once
}

func newBoundedListener(l net.Listener, max int) *boundedListener {
	return &boundedListener{l, make(chan struct{}, max)}
}
func (l *boundedListener) Accept() (net.Conn, error) {
	for {
		c, e := l.Listener.Accept()
		if e != nil {
			return nil, e
		}
		select {
		case l.slots <- struct{}{}:
			return &boundedConn{Conn: c, release: func() { <-l.slots }}, nil
		default:
			_ = c.Close()
		}
	}
}
func (c *boundedConn) Close() error { e := c.Conn.Close(); c.once.Do(c.release); return e }
