package main

import (
 "context"
 "crypto/tls"
 "crypto/x509"
 "errors"
 "net"
 "net/http"
 "net/url"
 "strings"
 "sync"
 "time"
)

// Only the private gateway supplied by the deployment is probed. No
// credentials, writes, DNS lookups, redirects or insecure TLS connections.
var discoveryPorts = []string{"443","8443","9443","10443"}

func certificateHost(cert *x509.Certificate, ip string) string {
 if cert==nil{return ""}
 if cert.VerifyHostname(ip)==nil{return ip}
 names:=map[string]bool{}
 for _,name:=range cert.DNSNames {
  name=strings.ToLower(strings.TrimSpace(name))
  if hostPattern.MatchString(name)&&!strings.Contains(name,"*")&&net.ParseIP(name)==nil{names[name]=true}
 }
 if len(names)!=1{return ""}
 for name:=range names{return name}
 return ""
}

func discoveredOrigin(host,port string) string {
 if port=="443"{return "https://"+host}
 return "https://"+net.JoinHostPort(host,port)
}

func probeRESTOrigin(ctx context.Context,ip,port string)(string,bool) {
 target:=net.JoinHostPort(ip,port)
 dial:=&net.Dialer{Timeout:time.Second}
 tlsDial:=func(ctx context.Context,host string)(*tls.Conn,error){
  td:=tls.Dialer{NetDialer:dial,Config:&tls.Config{ServerName:host,MinVersion:tls.VersionTLS12}}
  conn,err:=td.DialContext(ctx,"tcp4",target)
  if err!=nil{return nil,err}
  return conn.(*tls.Conn),nil
 }
 host:=ip
 conn,err:=tlsDial(ctx,ip)
 if err!=nil {
  // A failed verified handshake can expose the public certificate for
  // inspection. Its SAN is only a candidate, never accepted as trust.
  var ce *tls.CertificateVerificationError
  if !errors.As(err,&ce)||len(ce.UnverifiedCertificates)==0{return "",false}
  host=certificateHost(ce.UnverifiedCertificates[0],ip)
  if host==""||host==ip{return "",false}
  conn,err=tlsDial(ctx,host)
  if err!=nil{return "",false}
 }
 conn.Close()
 origin:=discoveredOrigin(host,port)
 tr:=&http.Transport{TLSClientConfig:&tls.Config{ServerName:host,MinVersion:tls.VersionTLS12},DialContext:func(ctx context.Context,network,address string)(net.Conn,error){
  h,p,e:=net.SplitHostPort(address)
  if e!=nil||!strings.EqualFold(h,host)||p!=port{return nil,errPrivateDNS}
  return dial.DialContext(ctx,"tcp4",target)
 }}
 defer tr.CloseIdleConnections()
 client:=http.Client{Transport:tr,Timeout:2*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,origin+"/rest/system/resource",nil)
 if err!=nil{return "",false}
 resp,err:=client.Do(req)
 if err!=nil{return "",false}
 resp.Body.Close()
 // RouterOS REST requires Basic authentication. Never send a password
 // during discovery; the subsequent onboarding still validates real access.
 if resp.StatusCode!=http.StatusUnauthorized||!strings.Contains(strings.ToLower(resp.Header.Get("WWW-Authenticate")),"basic"){return "",false}
 return origin,true
}

func discoverRESTOrigin(ctx context.Context,ip string,probe func(context.Context,string,string)(string,bool)) string {
 if !validPrivateIP(ip){return ""}
 var group sync.WaitGroup
 results:=make(chan string,len(discoveryPorts))
 for _,port:=range discoveryPorts {
  group.Go(func(){
   if origin,ok:=probe(ctx,ip,port);ok{
    u,e:=url.Parse(origin)
    if e!=nil||validateRESTOrigin(origin)!=nil{return}
    actual:=u.Port();if actual==""{actual="443"}
    if actual==port{results<-origin}
   }
  })
 }
 group.Wait();close(results)
 result:=""
 for candidate:=range results {
  if result!=""&&result!=candidate{return ""}
  result=candidate
 }
 return result
}

var restDiscoveryOnce sync.Once
var restDiscoveryURL string

func autoRESTOrigin(ip string) string {
 if !validPrivateIP(ip){return ""}
 restDiscoveryOnce.Do(func(){
  ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
  defer cancel()
  restDiscoveryURL=discoverRESTOrigin(ctx,ip,probeRESTOrigin)
 })
 return restDiscoveryURL
}
