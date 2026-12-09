package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
)

type dhcpDNSNetwork struct{ Address, Gateway, Domain, DNS, Options, OptionSet string }

func (a *application) dhcpDNSNetworks(ctx context.Context) ([]dhcpDNSNetwork, error) {
	if a.router == nil {
		return nil, errors.New("RouterOS não configurado")
	}
	rows, e := a.router.read(ctx, "/rest/ip/dhcp-server/network", "address,gateway,domain,dns-server,dhcp-option,dhcp-option-set")
	if e != nil {
		return nil, errors.New("não foi possível consultar redes DHCP pelo transporte configurado")
	}
	out := []dhcpDNSNetwork{}
	for _, r := range rows {
		if p, e := netip.ParsePrefix(r["address"]); e == nil && p.Addr().Is4() {
			out = append(out, dhcpDNSNetwork{p.Masked().String(), r["gateway"], r["domain"], r["dns-server"], r["dhcp-option"], r["dhcp-option-set"]})
		}
	}
	return out, nil
}
func dhcpDNSPlan(n dhcpDNSNetwork, st *resolverState, bind string) (string, string, error) {
	if st == nil || st.Config.Mode == "disabled" {
		return "", "", errors.New("ative e teste o resolvedor primeiro")
	}
	ip, e := netip.ParseAddr(bind)
	if e != nil || !ip.Is4() || !ip.IsPrivate() {
		return "", "", errors.New("implantação DHCPv4 exige IP privado IPv4 estável")
	}
	p, e := netip.ParsePrefix(n.Address)
	if e != nil || !p.Addr().Is4() {
		return "", "", errors.New("rede DHCP inválida")
	}
	covered := false
	for _, a := range st.ACL {
		if a.Contains(p.Masked().Addr()) && p.Bits() >= a.Bits() {
			covered = true
		}
	}
	if !covered {
		return "", "", errors.New("rede DHCP não está integralmente na ACL do resolvedor")
	}
	if n.Options != "" || n.OptionSet != "" {
		return "", "", errors.New("opções DHCP personalizadas exigem revisão manual")
	}
	raw := strings.TrimSpace(n.DNS)
	if raw == "" {
		return "", "", errors.New("DNS anterior herdado/indeterminado; revise manualmente")
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' })
	if len(parts) == 0 || len(parts) > 8 {
		return "", "", errors.New("lista DNS anterior inválida")
	}
	old := []string{}
	for _, part := range parts {
		v, e := netip.ParseAddr(strings.TrimSpace(part))
		if e != nil || !v.Is4() {
			return "", "", errors.New("lista DNS anterior exige revisão manual")
		}
		if v == ip {
			return "", "", errors.New("JekiTik já listado; valide antes de substituir")
		}
		old = append(old, v.String())
	}
	script := func(expected []string, target string) string {
		return fmt.Sprintf("{\n :local n [/ip/dhcp-server/network/find where address=\"%s\"];\n :if ([:len $n] != 1) do={ :error \"JekiTik: rede ausente ou ambigua\"; };\n :if (([:len [/ip/dhcp-server/network/get $n dhcp-option]] > 0) || ([:len [/ip/dhcp-server/network/get $n dhcp-option-set]] > 0)) do={ :error \"JekiTik: opcoes DHCP personalizadas; revise manualmente\"; };\n :local current [:tostr [/ip/dhcp-server/network/get $n dns-server]];\n :if (($current != \"%s\") && ($current != \"%s\")) do={ :error \"JekiTik: DNS mudou; revise antes de aplicar\"; };\n /ip/dhcp-server/network/set $n dns-server=\"%s\";\n :put \"JekiTik: confira DNS e renove o lease somente no cliente de teste\";\n}", p.Masked().String(), strings.Join(expected, ","), strings.Join(expected, ";"), target)
	}
	return script(old, ip.String()), script([]string{ip.String()}, strings.Join(old, ",")), nil
}
func (a *application) dnsDeployment(w http.ResponseWriter, r *http.Request) {
	if a.resolver == nil {
		respond(w, 503, map[string]string{"error": "resolvedor indisponível"})
		return
	}
	networks, e := a.dhcpDNSNetworks(r.Context())
	if e != nil {
		respond(w, 502, map[string]string{"error": e.Error()})
		return
	}
	if r.Method == "GET" {
		respond(w, 200, map[string]any{"networks": networks, "bind": a.resolver.bind, "live": a.resolver.live.Load()})
		return
	}
	var in struct {
		Network string
		Confirm bool
	}
	if !dnsInput(w, r, &in) {
		return
	}
	if !in.Confirm || !a.resolver.live.Load() || a.resolver.failure.Load() {
		respond(w, 400, map[string]string{"error": "confirme o teste do DNS em cliente autorizado"})
		return
	}
	for _, n := range networks {
		if n.Address == in.Network {
			apply, rollback, e := dhcpDNSPlan(n, a.resolver.current.Load(), a.resolver.bind)
			if e != nil {
				respond(w, 400, map[string]string{"error": e.Error()})
				return
			}
			respond(w, 200, map[string]any{"network": n, "apply": apply, "rollback": rollback, "executed": false})
			return
		}
	}
	respond(w, 404, map[string]string{"error": "rede não encontrada"})
}
