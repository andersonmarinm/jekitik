package accesscontrol

import (
	"context"
	"errors"
	"net/netip"
	"testing"
)

type fixtureLists struct {
	entries  map[string]map[netip.Addr]bool
	failOnce bool
	writes   int
}

func (f *fixtureLists) Addresses(_ context.Context, owner string) ([]netip.Addr, error) {
	var out []netip.Addr
	for a := range f.entries[owner] {
		out = append(out, a)
	}
	return out, nil
}
func (f *fixtureLists) Set(_ context.Context, owner string, addr netip.Addr, present bool) error {
	f.writes++
	if present {
		f.entries[owner][addr] = true
	} else {
		delete(f.entries[owner], addr)
	}
	if f.failOnce {
		f.failOnce = false
		return errors.New("resposta perdida")
	}
	return nil
}
func TestVerifiedRollbackAndIdempotence(t *testing.T) {
	a, b := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("2001:db8::1")
	f := fixtureLists{entries: map[string]map[netip.Addr]bool{"one": {a: true}, "two": {b: true}}, failOnce: true}
	var events []Change
	audit := func(c Change) { events = append(events, c) }
	call := func() error {
		return Reconcile(t.Context(), &f, "one", []netip.Addr{b}, []netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")}, audit)
	}
	if call() == nil || !f.entries["one"][a] || !f.entries["two"][b] || len(events) != 2 || !events[1].Rollback {
		t.Fatal(f, events)
	}
	if err := call(); err != nil {
		t.Fatal(err)
	}
	writes := f.writes
	if err := call(); err != nil || writes != f.writes || !f.entries["one"][b] || f.entries["one"][a] {
		t.Fatal(f, err)
	}
}
