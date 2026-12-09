package main

import (
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

type scheduledDNSRule struct {
	CIDR, Kind, Target, Decision string
	Days                         []int
	Start, End                   string
}

func minuteOfDay(s string) (int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, errors.New("horário HH:MM inválido")
	}
	h, e := strconv.Atoi(s[:2])
	m, f := strconv.Atoi(s[3:])
	if e != nil || f != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, errors.New("horário inválido")
	}
	return h*60 + m, nil
}
func validateScheduled(c resolverConfig, acl []netip.Prefix) (resolverConfig, error) {
	if len(c.Scheduled) > 64 {
		return c, errors.New("limite de 64 regras de horário")
	}
	if _, e := time.LoadLocation(config("JEKITIK_TIMEZONE", "America/Sao_Paulo")); e != nil {
		return c, errors.New("fuso horário inválido")
	}
	for i, r := range c.Scheduled {
		p, e := netip.ParsePrefix(strings.TrimSpace(r.CIDR))
		if e != nil || p.Addr().Is4In6() {
			return c, errors.New("CIDR de horário inválido")
		}
		p = p.Masked()
		ok := false
		for _, a := range acl {
			if a.Contains(p.Addr()) && p.Bits() >= a.Bits() {
				ok = true
			}
		}
		if !ok {
			return c, errors.New("horário fora das redes autorizadas")
		}
		v, e := validRule(dnsRule{r.Kind, r.Target, r.Decision})
		if e != nil || v.Decision == "delete" {
			return c, errors.New("política de horário inválida")
		}
		a, e := minuteOfDay(r.Start)
		b, f := minuteOfDay(r.End)
		if e != nil || f != nil || a == b || len(r.Days) == 0 || len(r.Days) > 7 {
			return c, errors.New("período inválido; início e fim devem ser diferentes")
		}
		seen := map[int]bool{}
		for _, day := range r.Days {
			if day < 0 || day > 6 || seen[day] {
				return c, errors.New("dias inválidos")
			}
			seen[day] = true
		}
		c.Scheduled[i] = scheduledDNSRule{p.String(), v.Kind, v.Target, v.Decision, r.Days, r.Start, r.End}
	}
	return c, nil
}
func scheduledMatches(r scheduledDNSRule, now time.Time) bool {
	a, e := minuteOfDay(r.Start)
	b, f := minuteOfDay(r.End)
	if e != nil || f != nil {
		return false
	}
	m := now.Hour()*60 + now.Minute()
	day := int(now.Weekday())
	if a < b {
		if m < a || m >= b {
			return false
		}
	} else {
		if m >= a {
		} else if m < b {
			day = (day + 6) % 7
		} else {
			return false
		}
	}
	for _, d := range r.Days {
		if day == d {
			return true
		}
	}
	return false
}
func ruleSpecificity(r dnsRule) int {
	switch r.Kind {
	case "domain":
		return 10000
	case "suffix":
		return 1000 + len(r.Target)
	case "app":
		return 100
	case "category":
		return 10
	}
	return 0
}
func winningDNSRule(matches []dnsRule) (dnsRule, bool) {
	var best dnsRule
	score := -1
	for _, r := range matches {
		v := ruleSpecificity(r)
		if v > score || v == score && r.Decision == "allow" && best.Decision != "allow" {
			best = r
			score = v
		}
	}
	return best, score >= 0
}
func (s *resolverState) policy(name string, ip netip.Addr, now time.Time) (bool, string) {
	d := classifyDomain(name)
	type candidate struct {
		rule  dnsRule
		scope string
		timed bool
	}
	var chosen []candidate
	longest := -1
	add := func(cidr string, r dnsRule, timed bool) {
		p, e := netip.ParsePrefix(cidr)
		if e != nil || !p.Contains(ip) {
			return
		}
		_, m := evaluateDNS(d, []dnsRule{r})
		if len(m) == 0 {
			return
		}
		if p.Bits() > longest {
			longest = p.Bits()
			chosen = nil
		}
		if p.Bits() == longest {
			chosen = append(chosen, candidate{r, cidr, timed})
		}
	}
	for _, r := range s.Config.Scoped {
		add(r.CIDR, dnsRule{r.Kind, r.Target, r.Decision}, false)
	}
	loc := s.Location
	if loc == nil {
		loc = time.UTC
	}
	for _, r := range s.Config.Scheduled {
		if scheduledMatches(r, now.In(loc)) {
			add(r.CIDR, dnsRule{r.Kind, r.Target, r.Decision}, true)
		}
	}
	if len(chosen) > 0 {
		timed := false
		for _, c := range chosen {
			timed = timed || c.timed
		}
		var rules []dnsRule
		scope := ""
		for _, c := range chosen {
			if c.timed == timed {
				rules = append(rules, c.rule)
				scope = c.scope
			}
		}
		if r, ok := winningDNSRule(rules); ok {
			prefix := scope + ":"
			if timed {
				prefix += "horario:"
			}
			return r.Decision == "block", prefix + r.Kind + ":" + r.Target
		}
	}
	_, matches := evaluateDNS(d, s.Rules)
	if r, ok := winningDNSRule(matches); ok {
		return r.Decision == "block", r.Kind + ":" + r.Target
	}
	return false, ""
}
func (a *application) dnsPolicyTest(w http.ResponseWriter, r *http.Request) {
	var in struct{ Domain, IP, At string }
	if !dnsInput(w, r, &in) {
		return
	}
	name, e := normalizeDomain(in.Domain)
	ip, ie := netip.ParseAddr(in.IP)
	if e != nil || ie != nil || ip.Is4In6() {
		respond(w, 400, map[string]string{"error": "Informe domínio válido e IP de origem."})
		return
	}
	now := time.Now()
	if in.At != "" {
		now, e = time.Parse(time.RFC3339, in.At)
		if e != nil {
			respond(w, 400, map[string]string{"error": "Data/hora RFC3339 inválida."})
			return
		}
	}
	s := a.resolver
	if s == nil {
		dnsError(w)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.current.Load()
	if st == nil || st.Config.Mode == "disabled" {
		respond(w, 409, map[string]string{"error": "Ative monitoramento antes de testar políticas."})
		return
	}
	if !st.allowed(ip) {
		respond(w, 400, map[string]string{"error": "IP fora das redes autorizadas."})
		return
	}
	b, p := st.policy(name, ip, now)
	decision := "allow"
	if b {
		decision = "block"
	}
	respond(w, 200, map[string]any{"domain": classifyDomain(name), "decision": decision, "policy": p, "mode": st.Config.Mode, "applied": false, "at": now.Format(time.RFC3339), "ip": ip.String()})
}
