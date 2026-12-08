package accesscontrol

import (
	"net/netip"
	"slices"
	"testing"
)

func TestConnectionIsolation(t *testing.T) {
	ip := netip.MustParseAddr
	owned := map[netip.Addr]string{ip("192.0.2.2"): "one", ip("192.0.2.3"): "two", ip("2001:db8::2"): "one"}
	infrastructure := []netip.Prefix{netip.MustParsePrefix("198.51.100.1/32")}
	snapshot := []Connection{
		{"a", ip("192.0.2.2"), ip("203.0.113.4"), "one", true, false, true},
		{"b", ip("192.0.2.3"), ip("203.0.113.4"), "two", true, false, true},
		{"c", ip("192.0.2.2"), ip("198.51.100.1"), "one", true, false, false},
		{"d", ip("2001:db8::2"), ip("2001:db8:1::1"), "one", true, false, false},
		{"e", ip("192.0.2.2"), ip("203.0.113.4"), "one", true, true, false},
	}
	plan, err := PlanConnections("one", owned, infrastructure, snapshot, true)
	if err != nil || !slices.Equal(plan.IDs, []string{"a", "d"}) || !slices.Equal(plan.FastTracked, []string{"a"}) {
		t.Fatal(plan, err)
	}
	snapshot[0].Owner = "two"
	if plan, err := PlanConnections("one", owned, infrastructure, snapshot, true); err == nil || len(plan.IDs) != 0 {
		t.Fatal("ambiguous ownership")
	}
}

func TestFastTrackPrecedence(t *testing.T) {
	protected := []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}
	a := netip.MustParseAddr("192.0.2.1")
	flow := FlowSnapshot{Connection{"fixture", a, netip.MustParseAddr("203.0.113.2"), "device", true, false, true}, "wan"}
	rules := []ForwardRule{{Action: "fasttrack-connection", Scope: "established"}, {Action: "drop", Scope: "owned-device-to-internet"}}
	plan := func() (ConnectionPlan, error) {
		return PlanEstablished("device", map[netip.Addr]string{a: "device"}, protected, []FlowSnapshot{flow}, map[string]bool{"wan": true}, rules)
	}
	if _, err := plan(); err == nil {
		t.Fatal("unsafe precedence accepted")
	}
	rules[0], rules[1] = rules[1], rules[0]
	got, err := plan()
	if err != nil || len(got.FastTracked) != 1 {
		t.Fatal(got, err)
	}
	flow.Egress = "management"
	if _, err = plan(); err == nil {
		t.Fatal("unverified egress accepted")
	}
}
