package main

import (
	"context"
	"errors"
	"net"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestR11DesiredSurvivesBindFailure(t *testing.T) {
	db, e := openDatabase(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	u, e := net.ListenPacket("udp", "127.0.0.2:0")
	if e != nil {
		t.Fatal(e)
	}
	defer u.Close()
	_, port, _ := net.SplitHostPort(u.LocalAddr().String())
	s := newDNSResolver(db, "127.0.0.2", port, "0")
	defer s.close()
	c := defaultResolverConfig()
	c.Mode = "monitor"
	c.ACL = []string{"127.0.0.0/8"}
	c.Upstreams = []string{"127.0.0.1:9"}
	if e = s.applyDesired(context.Background(), c, "test"); !errors.Is(e, syscall.EADDRINUSE) {
		t.Fatalf("expected original errno, got %v", e)
	}
	desired, attempt, e := s.desiredConfig()
	if e != nil || desired.Mode != "monitor" || attempt.Code != "address_in_use" || !strings.Contains(attempt.Error, "UDP DNS") {
		t.Fatalf("desired lost: %v %v %v", desired, attempt, e)
	}
	applied, e := readResolverConfig(db)
	if e != nil || applied.Mode != "disabled" || s.live.Load() {
		t.Fatal("failed config applied")
	}
	s.close()
	s2 := newDNSResolver(db, "127.0.0.2", port, "0")
	defer s2.close()
	if e = s2.load(context.Background()); e != nil {
		t.Fatal(e)
	}
	desired, attempt, e = s2.desiredConfig()
	if e != nil || desired.Mode != "monitor" || attempt.Code != "address_in_use" {
		t.Fatal("restart lost pending config")
	}
	u.Close()
	if e = s2.applyDesired(context.Background(), desired, "retry"); e != nil {
		t.Fatal(e)
	}
	desired, attempt, e = s2.desiredConfig()
	if e != nil || !s2.live.Load() || attempt.Error != "" || desired.Mode != "monitor" {
		t.Fatal("retry failed")
	}
	status, e := s2.statusLocked()
	if e != nil || status["effectiveMode"] != "monitor" {
		t.Fatal("effective state")
	}
	report := s2.diagnosticsLocked(true)
	for _, p := range report["ports"].([]portDiagnostic) {
		if p.Port == port && p.Status != "active" {
			t.Fatal("diagnostic disturbed live service")
		}
	}
	s2.close()
	s3 := newDNSResolver(db, "127.0.0.2", port, "0")
	defer s3.close()
	if e = s3.load(context.Background()); e != nil || !s3.live.Load() {
		t.Fatal("applied config not restored")
	}
}
func TestR11Errno(t *testing.T) {
	for e, w := range map[error]string{syscall.EACCES: "permission_denied", syscall.EPERM: "operation_not_permitted", syscall.EADDRINUSE: "address_in_use", syscall.EADDRNOTAVAIL: "address_not_available"} {
		if dnsErrorCode(e) != w {
			t.Fatal(e)
		}
	}
	_ = time.Second
}
