//go:build !linux

package main

import "net"

func dnsListenPacket(network, address string) (net.PacketConn, error) {
	return net.ListenPacket(network, address)
}
func dnsListen(network, address string) (net.Listener, error) { return net.Listen(network, address) }
