package main

import (
 "context"
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "time"
)

type onboardingConfig struct {
 URL string
 Source string
 CA string
 Password string
}

var hostPattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9.-]{0,252}$")
var secretPattern = regexp.MustCompile("^[a-f0-9]{64}$")

func validateOnboarding(c onboardingConfig) error {
 u, err := url.Parse(c.URL)
 if err != nil || u.Scheme != "https" || !hostPattern.MatchString(u.Hostname()) || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") || u.RawPath != "" {
  return errors.New("informe a origem HTTPS do RouterOS (hostname ou IPv4, sem /rest)")
 }
 if u.Port() != "" {
  p, err := strconv.Atoi(u.Port()); if err != nil || p < 1 || p > 65535 { return errors.New("porta inválida") }
 }
 source, err := netip.ParseAddr(c.Source)
 if err != nil || !source.Is4() || !source.IsPrivate() { return errors.New("informe o IPv4 privado de origem do container") }
 if len(c.CA) > 32768 { return errors.New("CA excede o limite") }
 return nil
}

// Resolve and dial only RFC1918 IPv4, including on every subsequent connection.
func privateRouterDial(ctx context.Context, network, address string) (net.Conn,error) {
 host, port, err := net.SplitHostPort(address); if err != nil { return nil,err }
 ips, err := net.DefaultResolver.LookupNetIP(ctx,"ip4",host); if err != nil { return nil,err }
 if len(ips)==0 { return nil,errors.New("DNS sem IPv4") }
 for _, ip := range ips { if !ip.Is4() || !ip.IsPrivate() { return nil,errors.New("destino REST fora da rede privada") } }
 dial := net.Dialer{Timeout: 4*time.Second}
 for _, ip := range ips { conn,err := dial.DialContext(ctx,"tcp4",net.JoinHostPort(ip.String(),port)); if err==nil { return conn,nil } }
 return nil,errors.New("destino REST indisponível")
}

func onboardingRouter(c onboardingConfig) (*router,error) {
 if err:=validateOnboarding(c);err!=nil{return nil,err}
 if !secretPattern.MatchString(c.Password) { return nil,errors.New("credencial local inválida") }
 roots,err:=x509.SystemCertPool(); if err!=nil{return nil,err}
 if c.CA!="" && !roots.AppendCertsFromPEM([]byte(c.CA)){return nil,errors.New("CA inválida")}
 transport:=http.DefaultTransport.(*http.Transport).Clone()
 transport.Proxy=nil
 transport.DialContext=privateRouterDial
 transport.TLSClientConfig=&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}
 return &router{endpoint:c.URL,username:"jekitik",password:c.Password,client:&http.Client{
  Transport:transport,Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse},
 }},nil
}

func readOnboarding(dir,name string)(onboardingConfig,error){
 var c onboardingConfig
 path:=filepath.Join(dir,name)
 if err:=privateMode(path,0600,false);err!=nil{return c,err}
 f,err:=os.Open(path);if err!=nil{return c,err};defer f.Close()
 d:=json.NewDecoder(io.LimitReader(f,65536))
 d.DisallowUnknownFields()
 if d.Decode(&c)!=nil||d.Decode(new(any))!=io.EOF||!secretPattern.MatchString(c.Password){return c,errors.New("arquivo REST inválido")}
 return c,validateOnboarding(c)
}

func saveOnboarding(dir,name string,c onboardingConfig)error{
 f,err:=os.CreateTemp(dir,".router-");if err!=nil{return err}
 defer os.Remove(f.Name())
 defer f.Close()
 if err=json.NewEncoder(f).Encode(c);err!=nil{return err}
 if err=f.Sync();err!=nil{return err}
 if err=f.Close();err!=nil{return err}
 return os.Rename(f.Name(),filepath.Join(dir,name))
}

// Values interpolated here are restricted to an IPv4 address and random hex.
func integrationScript(c onboardingConfig)string{
 return fmt.Sprintf("{\n"+
  "  :local source %s;\n"+
  "  :local svc [/ip/service/find where name=\"www-ssl\" and dynamic=no];\n"+
  "  :if ([:len $svc] != 1) do={ :error \"Jekitik: confira www-ssl\"; }\n"+
  "  :if ([/ip/service/get $svc disabled] = true) do={ :error \"Jekitik: habilite HTTPS seguro antes de continuar\"; }\n"+
  "  :local cert [/ip/service/get $svc certificate];\n"+
  "  :if ([/ip/service/webserver/get rest-secure] != true) do={ :error \"Jekitik: habilite REST HTTPS\"; }\n"+
  "  :if ([/ip/service/webserver/get rest-plain] = true) do={ :error \"Jekitik: desabilite REST HTTP\"; }\n"+
  "  :local allowed [/ip/service/get $svc available-from];\n"+
  "  :if ([:len $allowed] = 0) do={ :error \"Jekitik: restrinja origens do www-ssl antes de continuar\"; }\n"+
  "  :local permitted false;\n"+
  "  :foreach prefix in=$allowed do={ :if ($source in $prefix) do={ :set permitted true; } }\n"+
  "  :if (!$permitted) do={ :error \"Jekitik: autorize o IP do container em www-ssl\"; }\n"+
  "  :if (($cert = \"\") || ($cert = \"none\")) do={ :error \"Jekitik: configure certificado HTTPS\"; }\n"+
  "  :if (([:len [/user/find where name=\"jekitik\"]] > 0) || ([:len [/user/group/find where name=\"jekitik-read\"]] > 0)) do={ :error \"Jekitik: conta ou grupo existente; nao sobrescrito. Teste a conexao se ja executou este script.\"; }\n"+
  "  /user/group/add name=jekitik-read policy=read,api,rest-api;\n"+
  "  :onerror failure in={ /user/add name=jekitik group=jekitik-read address=($source . \"/32\") password=\"%s\" comment=\"Jekitik REST read-only\"; } do={ /user/group/remove [/user/group/find where name=\"jekitik-read\"]; :error \"Jekitik: falha ao criar conta\"; }\n"+
  "  :put \"Jekitik: conta criada. Volte ao portal e teste a conexao.\";\n"+
  "}",c.Source,c.Password)
}

func (a *application) onboardingAvailable(w http.ResponseWriter)bool{
 if !a.secure || a.dataDir=="" || a.inventory==nil {
  respond(w,403,map[string]string{"error":"Assistente disponível somente no portal HTTPS."});return false
 }
 if a.router!=nil {
  respond(w,409,map[string]string{"error":"A integração já está configurada. Nenhuma credencial foi alterada."});return false
 }
 return true
}

func (a *application) generateOnboarding(w http.ResponseWriter,r *http.Request){
 if !a.onboardingAvailable(w){return}
 var c onboardingConfig
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,65536));d.DisallowUnknownFields()
 if d.Decode(&c)!=nil||d.Decode(new(any))!=io.EOF||c.Password!="" {
  respond(w,400,map[string]string{"error":"Parâmetros inválidos."});return
 }
 c.URL=strings.TrimSpace(c.URL);c.Source=strings.TrimSpace(c.Source)
 if err:=validateOnboarding(c);err!=nil{respond(w,400,map[string]string{"error":err.Error()});return}
 old,err:=readOnboarding(a.dataDir,"router-pending.json")
 if err==nil{
  if old.Source!=c.Source {respond(w,409,map[string]string{"error":"Já existe um script pendente para outro IP de origem. Revise a instalação anterior antes de trocar o endereço."});return}
  c.Password=old.Password
 }else if errors.Is(err,os.ErrNotExist){
  raw:=make([]byte,32);if _,err=rand.Read(raw);err!=nil{respond(w,500,map[string]string{"error":"Falha ao gerar senha."});return};c.Password=hex.EncodeToString(raw)
 }else{respond(w,500,map[string]string{"error":"Configuração pendente inválida."});return}
 candidate,err:=onboardingRouter(c)
 if err!=nil{respond(w,400,map[string]string{"error":"Parâmetros HTTPS ou CA inválidos."});return}
 candidate.client.CloseIdleConnections()
 if err=saveOnboarding(a.dataDir,"router-pending.json",c);err!=nil{respond(w,500,map[string]string{"error":"Falha ao guardar configuração local."});return}
 respond(w,200,map[string]string{"script":integrationScript(c)})
}

func (a *application) connectOnboarding(w http.ResponseWriter,r *http.Request){
 if !a.onboardingAvailable(w){return}
 var empty struct{}
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,1024));d.DisallowUnknownFields()
 if d.Decode(&empty)!=nil||d.Decode(new(any))!=io.EOF {respond(w,400,map[string]string{"error":"Solicitação inválida."});return}
 c,err:=readOnboarding(a.dataDir,"router-pending.json")
 if err!=nil{respond(w,409,map[string]string{"error":"Gere o script primeiro."});return}
 candidate,err:=onboardingRouter(c)
 if err!=nil{respond(w,400,map[string]string{"error":"Configuração HTTPS inválida."});return}
 resource,err:=candidate.resource(r.Context())
 if err!=nil{candidate.client.CloseIdleConnections();respond(w,502,map[string]string{"error":"Não foi possível autenticar o REST HTTPS. Verifique o script, certificado, DNS, firewall e origem autorizada."});return}
 if err=os.Rename(filepath.Join(a.dataDir,"router-pending.json"),filepath.Join(a.dataDir,"router-connection.json"));err!=nil{
  candidate.client.CloseIdleConnections();respond(w,500,map[string]string{"error":"Falha ao confirmar configuração local."});return
 }
 a.router=candidate
 a.inventory.router=candidate
 if a.pollContext!=nil {go a.inventory.poll(a.pollContext)}
 respond(w,200,map[string]any{"connected":true,"model":resource["board-name"],"version":resource["version"]})
}
