// Package accesscontrol evaluates connection snapshots before a policy is applied.
package accesscontrol

import (
	"errors"
	"net/netip"
	"slices"
)

// Connection contains the original (pre-NAT) endpoints. Attribution and egress
// are resolved by the caller; an incomplete snapshot cannot authorize a change.
type Connection struct {
	ID                                    string
	Source, Destination                   netip.Addr
	Owner                                 string
	Internet, Administrative, FastTracked bool
}

type ConnectionPlan struct {
	IDs         []string
	FastTracked []string
}

// PlanConnections selects only attributable, outbound internet connections of
// the target. Rules governing future connections must already be effective.
func PlanConnections(target string, addresses map[netip.Addr]string, protected []netip.Prefix, snapshot []Connection, rulesVerified bool) (ConnectionPlan, error) {
	var plan ConnectionPlan
	if !rulesVerified || target == "" || len(protected) == 0 {
		return plan, errors.New("faltam as proteções ou a verificação das regras")
	}
	for _, c := range snapshot {
		source, destination := c.Source.Unmap(), c.Destination.Unmap()
		if addresses[source] != target || !c.Internet || c.Administrative {
			continue
		}
		if c.Owner != target || c.ID == "" || !source.IsGlobalUnicast() || !destination.IsGlobalUnicast() {
			return ConnectionPlan{}, errors.New("atribuição de conexão incompleta")
		}
		if slices.ContainsFunc(protected, func(p netip.Prefix) bool { return p.Contains(source) || p.Contains(destination) }) {
			continue
		}
		if !slices.Contains(plan.IDs, c.ID) {
			plan.IDs = append(plan.IDs, c.ID)
		}
		if c.FastTracked && !slices.Contains(plan.FastTracked, c.ID) {
			plan.FastTracked = append(plan.FastTracked, c.ID)
		}
	}
	return plan, nil
}
