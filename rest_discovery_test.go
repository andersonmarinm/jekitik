package main

import (
 "context"
 "crypto/x509"
 "net"
 "sync"
 "testing"
)

func TestCertificateDiscoveryHost(t *testing.T){
 ip:="192.168.190.193"
 for _,tc:=range []struct{cert *x509.Certificate;want string}{
  {&x509.Certificate{DNSNames:[]string{"router.example.net"}},"router.example.net"},
  {&x509.Certificate{IPAddresses:[]net.IP{net.ParseIP(ip)},DNSNames:[]string{"router.example.net"}},ip},
  {&x509.Certificate{DNSNames:[]string{"*.example.net"}},""},
  {&x509.Certificate{DNSNames:[]string{"a.example.net","b.example.net"}},""},
  {&x509.Certificate{},""},
  {nil,""},
 }{if got:=certificateHost(tc.cert,ip);got!=tc.want{t.Fatalf("host %q want %q",got,tc.want)}}
}

func TestRESTDiscoveryPortsAndScope(t *testing.T){
 for _,tc:=range []struct{ip string;ports map[string]string;want string;calls int}{
  {"192.168.190.193",map[string]string{"8443":"https://router.example.net:8443"},"https://router.example.net:8443",4},
  {"10.2.3.1",map[string]string{"443":"https://10.2.3.1"},"https://10.2.3.1",4},
  {"10.2.3.1",map[string]string{"443":"https://a.example.net","8443":"https://b.example.net:8443"},"",4},
  {"10.2.3.1",map[string]string{"8443":"https://bad.example.net:443"},"",4},
  {"10.2.3.1",nil,"",4},
  {"8.8.8.8",nil,"",0},
  {"127.0.0.1",nil,"",0},
 }{
  var mu sync.Mutex
  calls:=0
  got:=discoverRESTOrigin(t.Context(),tc.ip,func(_ context.Context,ip,port string)(string,bool){
   mu.Lock();calls++;mu.Unlock()
   if ip!=tc.ip{t.Error("probe escaped gateway")}
   v,ok:=tc.ports[port];return v,ok
  })
  if got!=tc.want||calls!=tc.calls{t.Fatalf("origin=%q calls=%d want %q/%d",got,calls,tc.want,tc.calls)}
 }
}

func TestRESTOriginFormatting(t *testing.T){
 if discoveredOrigin("router.example.net","443")!="https://router.example.net"||discoveredOrigin("router.example.net","8443")!="https://router.example.net:8443"{t.Fatal("incorrect origin")}
}
