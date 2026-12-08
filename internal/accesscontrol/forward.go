package accesscontrol

import (
	"errors"
	"net/netip"
)

// ForwardRule describes an enabled rule in the relevant family and forward
// chain. The caller must classify match conditions; unknown predicates prevent
// a proof of precedence. Existing rules are never edited by this analysis.
type ForwardRule struct {
	Action, Scope string
	Disabled      bool
}

func VerifyForwardOrder(rules []ForwardRule) error {
	for _, rule := range rules {
		if rule.Disabled || rule.Scope == "unrelated" {
			continue
		}
		if rule.Action == "drop" && rule.Scope == "owned-device-to-internet" {
			return nil
		}
		return errors.New("precedência do bloqueio seletivo não comprovada")
	}
	return errors.New("regra seletiva ausente")
}

type FlowSnapshot struct {
	Connection
	Egress string
}

func PlanEstablished(target string, current map[netip.Addr]string, protected []netip.Prefix, flows []FlowSnapshot, wan map[string]bool, rules []ForwardRule) (ConnectionPlan, error) {
	if err := VerifyForwardOrder(rules); err != nil {
		return ConnectionPlan{}, err
	}
	var verified []Connection
	for _, flow := range flows {
		if !flow.Internet || flow.Administrative || current[flow.Source.Unmap()] != target {
			continue
		}
		if !wan[flow.Egress] {
			return ConnectionPlan{}, errors.New("saída WAN não confirmada")
		}
		verified = append(verified, flow.Connection)
	}
	return PlanConnections(target, current, protected, verified, true)
}
