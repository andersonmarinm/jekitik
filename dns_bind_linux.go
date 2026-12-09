//go:build linux

package main

import (
	"golang.org/x/sys/unix"
	"net"
	"os"
	"runtime"
)

// The OCI executable has only CAP_NET_BIND_SERVICE in its file permitted set.
// Temporarily enable it on the thread performing bind, never on the whole process.
// If the runtime strips the capability, still try ordinary bind and report its errno.
func withDNSBindCapability(fn func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hdr := unix.CapUserHeader{Version: unix.LINUX_CAPABILITY_VERSION_3}
	var data [2]unix.CapUserData
	const bit = uint32(1) << unix.CAP_NET_BIND_SERVICE
	if unix.Capget(&hdr, &data[0]) != nil || data[0].Permitted&bit == 0 || data[0].Effective&bit != 0 {
		return fn()
	}
	original := data
	data[0].Effective |= bit
	if unix.Capset(&hdr, &data[0]) != nil {
		return fn()
	}
	defer func() {
		if unix.Capset(&hdr, &original[0]) != nil {
			// Never continue if the temporary effective capability cannot be removed.
			os.Exit(1)
		}
	}()
	return fn()
}
func dnsListenPacket(network, address string) (l net.PacketConn, e error) {
	e = withDNSBindCapability(func() error { var err error; l, err = net.ListenPacket(network, address); return err })
	return
}
func dnsListen(network, address string) (l net.Listener, e error) {
	e = withDNSBindCapability(func() error { var err error; l, err = net.Listen(network, address); return err })
	return
}
