package accesscontrol

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"time"
)

// OwnedLists is scoped to the device's managed entries. Set is idempotent;
// adapters must preserve entries belonging to other owners, including on retry.
type OwnedLists interface {
	Addresses(context.Context, string) ([]netip.Addr, error)
	Set(context.Context, string, netip.Addr, bool) error
}

type Change struct {
	Address  netip.Addr
	Present  bool
	Rollback bool
	Err      error
}

func canonical(input []netip.Addr) ([]netip.Addr, error) {
	out := make([]netip.Addr, 0, len(input))
	for _, addr := range input {
		addr = addr.Unmap()
		if !addr.IsGlobalUnicast() || addr.Zone() != "" {
			return nil, errors.New("endereço inelegível")
		}
		out = append(out, addr)
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return slices.Compact(out), nil
}

func delta(before, after []netip.Addr) []Change {
	var plan []Change
	for _, addr := range before {
		if !slices.Contains(after, addr) {
			plan = append(plan, Change{Address: addr})
		}
	}
	for _, addr := range after {
		if !slices.Contains(before, addr) {
			plan = append(plan, Change{Address: addr, Present: true})
		}
	}
	return plan
}

// Reconcile is called under a single-writer lease for owner. On uncertain
// writes it refreshes the backend before compensating, including after timeouts.
func Reconcile(ctx context.Context, backend OwnedLists, owner string, desired []netip.Addr, protected []netip.Prefix, audit func(Change)) error {
	if owner == "" || len(protected) == 0 || audit == nil {
		return errors.New("faltam proprietário, redes protegidas ou auditoria")
	}
	for _, prefix := range protected {
		if !prefix.IsValid() || prefix.Addr().Is4In6() {
			return errors.New("prefixo de proteção inválido")
		}
	}
	target, err := canonical(desired)
	if err != nil {
		return err
	}
	for _, addr := range target {
		if slices.ContainsFunc(protected, func(p netip.Prefix) bool { return p.Contains(addr) }) {
			return errors.New("alvo protegido")
		}
	}
	read := func(ctx context.Context) ([]netip.Addr, error) {
		current, err := backend.Addresses(ctx, owner)
		if err != nil {
			return nil, err
		}
		return canonical(current)
	}
	current, err := read(ctx)
	if err != nil {
		return err
	}
	apply := func(ctx context.Context, from, to []netip.Addr, rollback bool) error {
		for _, change := range delta(from, to) {
			change.Rollback = rollback
			change.Err = backend.Set(ctx, owner, change.Address, change.Present)
			audit(change)
			if change.Err != nil {
				return change.Err
			}
		}
		observed, err := read(ctx)
		if err != nil {
			return err
		}
		if !slices.Equal(observed, to) {
			return errors.New("estado observado diverge do solicitado")
		}
		return nil
	}
	if err = apply(ctx, current, target, false); err == nil {
		return nil
	}
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	observed, recoveryErr := read(recovery)
	if recoveryErr == nil {
		// Newly protected entries must stay released even during compensation.
		restore := slices.DeleteFunc(slices.Clone(current), func(addr netip.Addr) bool {
			return slices.ContainsFunc(protected, func(p netip.Prefix) bool { return p.Contains(addr) })
		})
		recoveryErr = apply(recovery, observed, restore, true)
	}
	if recoveryErr != nil {
		return errors.Join(err, fmt.Errorf("rollback pendente: %w", recoveryErr))
	}
	return err
}
