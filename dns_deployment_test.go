package main

import (
	"net/netip"
	"strings"
	"testing"
)

func TestDHCPDNSPlan(t *testing.T) {
	st := &resolverState{Config: resolverConfig{Mode: "monitor"}, ACL: []netip.Prefix{netip.MustParsePrefix("192.168.88.0/24")}}
	n := dhcpDNSNetwork{Address: "192.168.88.0/24", DNS: "192.168.88.1,192.168.88.2"}
	a, r, e := dhcpDNSPlan(n, st, "192.168.88.10")
	if e != nil || !strings.Contains(a, "dns-server=\"192.168.88.10\"") || !strings.Contains(r, "dns-server=\"192.168.88.1,192.168.88.2\"") {
		t.Fatal("apply/rollback")
	}
	n.DNS = ""
	if _, _, e = dhcpDNSPlan(n, st, "192.168.88.10"); e == nil {
		t.Fatal("unknown inherited DNS")
	}
	n.DNS = "192.168.88.1"
	n.Address = "192.168.89.0/24"
	if _, _, e = dhcpDNSPlan(n, st, "192.168.88.10"); e == nil {
		t.Fatal("outside ACL")
	}
}
