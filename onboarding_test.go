package main

import (
 "context"
 "errors"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestOnboardingValidationAndSecret(t *testing.T){
 c:=onboardingConfig{URL:"https://router.example.local:8443",Source:"192.168.88.10",Password:strings.Repeat("a",64)}
 if err:=validateOnboarding(c);err!=nil{t.Fatal(err)}
 for _, bad:=range []string{"http://router","https://user:pass@router","https://router/rest","https://router?x=1","https://router:99999"} {
  b:=c;b.URL=bad;if validateOnboarding(b)==nil{t.Fatal("invalid URL accepted")}
 }
 b:=c;b.Source="192.168.88.10; /user/remove";if validateOnboarding(b)==nil{t.Fatal("injection accepted")}
 if _,err:=privateRouterDial(context.Background(),"tcp","127.0.0.1:443");err==nil{t.Fatal("loopback allowed")}
 if _,err:=privateRouterDial(context.Background(),"tcp","1.1.1.1:443");err==nil{t.Fatal("public destination allowed")}
 dir:=t.TempDir()
 if err:=saveOnboarding(dir,"router-pending.json",c);err!=nil{t.Fatal(err)}
 stored,err:=readOnboarding(dir,"router-pending.json");if err!=nil||stored!=c{t.Fatal("pending not preserved")}
 if err:=os.Chmod(filepath.Join(dir,"router-pending.json"),0644);err!=nil{t.Fatal(err)}
 if _,err:=readOnboarding(dir,"router-pending.json");err==nil{t.Fatal("insecure permissions accepted")}
 if _,err:=readOnboarding(dir,"missing.json");!errors.Is(err,os.ErrNotExist){t.Fatal("missing file not distinguished")}
 script:=integrationScript(c)
 for _,expected:=range []string{"policy=read,api,rest-api","192.168.88.10","password=\""+c.Password+"\"","nao sobrescrito"}{if !strings.Contains(script,expected){t.Fatal("script invariant failed")}}
 if strings.Contains(script,"policy=read,write")||strings.Contains(script,"/ip/service/set"){t.Fatal("unexpected write policy or service change")}
}
func TestOnboardingRequiresAuthentication(t *testing.T){
 db,err:=openDatabase(t.TempDir());if err!=nil{t.Fatal(err)};defer db.Close()
 app:=&application{db:db,secure:true}
 req:=httptest.NewRequest(http.MethodPost,"https://portal.example/api/onboarding/generate",strings.NewReader("{}"))
 req.Header.Set("Origin","https://portal.example");req.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder();app.handler().ServeHTTP(w,req)
 if w.Code!=401||strings.Contains(w.Body.String(),"password"){t.Fatal("unauthenticated request not rejected")}
}

func TestOnboardingAuthenticatedGeneration(t *testing.T){
 dir:=t.TempDir()
 db,err:=openDatabase(dir);if err!=nil{t.Fatal(err)};defer db.Close()
 inv,err:=configuredInventory(db,nil);if err!=nil{t.Fatal(err)}
 app:=&application{db:db,secure:true,dataDir:dir,inventory:inv,bootstrap:"fixture-installation-token-only",attempts:make(chan struct{},1)}
 handler:=app.handler()
 const origin="https://portal.example"
 post:=func(path,body string,cookie *http.Cookie,want int)*httptest.ResponseRecorder{
  t.Helper()
  req:=httptest.NewRequest(http.MethodPost,origin+path,strings.NewReader(body))
  req.Header.Set("Origin",origin);req.Header.Set("Content-Type","application/json")
  if cookie!=nil{req.AddCookie(cookie)}
  w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
  if w.Code!=want{t.Fatalf("%s: expected %d, got %d",path,want,w.Code)}
  if w.Header().Get("Cache-Control")!="no-store"{t.Fatal("API cacheable")}
  return w
 }
 cookie:=post("/api/setup",`{"username":"operador","password":"test-password-only","token":"fixture-installation-token-only"}`,nil,200).Result().Cookies()[0]
 const input=`{"URL":"https://router.example.local","Source":"192.168.88.10","CA":""}`
 generate:=func()string{
  w:=post("/api/onboarding/generate",input,cookie,200)
  var output map[string]string
  if json.Unmarshal(w.Body.Bytes(),&output)!=nil||output["script"]==""{t.Fatal("missing script")}
  return output["script"]
 }
 first:=generate()
 pending,err:=readOnboarding(dir,"router-pending.json")
 if err!=nil||!secretPattern.MatchString(pending.Password)||!strings.Contains(first,pending.Password){t.Fatal("generated secret missing")}
 if second:=generate();second!=first{t.Fatal("retry changed pending secret")}
 post("/api/onboarding/generate",`{"URL":"https://router.example.local","Source":"192.168.88.11"}`,cookie,409)
 app.router=&router{}
 post("/api/onboarding/generate",input,cookie,409)
 post("/api/onboarding/connect","{}",cookie,409)
 if _,err=os.Stat(filepath.Join(dir,"router-connection.json"));!errors.Is(err,os.ErrNotExist){t.Fatal("untested credential activated")}
}

func TestCustomRESTUserAndManualSecret(t *testing.T) {
 c:=onboardingConfig{URL:"https://router.example.local:8443",Source:"192.168.190.201",Username:"jekitik-lab",Password:strings.Repeat("b",64)}
 if err:=validateOnboarding(c);err!=nil{t.Fatal(err)}
 script:=integrationScript(c)
 for _,part:=range []string{`name="jekitik-lab"`,`name="jekitik-lab-read"`,`group="jekitik-lab-read"`, "policy=read,api,rest-api"} {
  if !strings.Contains(script,part){t.Fatalf("missing custom identity: %s",part)}
 }
 if strings.Contains(script,`name="jekitik"`)||strings.Contains(script,"/ip/service/set")||strings.Contains(script,"policy=read,write"){t.Fatal("production or service mutation")}
 bad:=c;bad.Username=`lab"; /user/remove`
 if validateOnboarding(bad)==nil||integrationScript(bad)!=""{t.Fatal("unsafe username accepted")}
 c.Manual=true
 if integrationScript(c)!=""{t.Fatal("manual secret must never appear in a script")}
 candidate,err:=onboardingRouter(c);if err!=nil{t.Fatal(err)}
 if candidate.username!="jekitik-lab"||candidate.password!=c.Password{t.Fatal("credential selection failed")}
 if candidate.client.Transport.(*http.Transport).TLSClientConfig.InsecureSkipVerify {t.Fatal("TLS verification disabled")}
 if !strings.Contains(restConnectionError(routerHTTPError(401)),"401")||!strings.Contains(restConnectionError(routerHTTPError(403)),"403"){t.Fatal("authentication errors not distinguished")}
}

func TestManualCredentialStagingNoEcho(t *testing.T) {
 dir:=t.TempDir()
 db,err:=openDatabase(dir);if err!=nil{t.Fatal(err)};defer db.Close()
 inv,err:=configuredInventory(db,nil);if err!=nil{t.Fatal(err)}
 app:=&application{db:db,secure:true,dataDir:dir,inventory:inv,bootstrap:"fixture-installation-token-only",attempts:make(chan struct{},1)}
 handler:=app.handler()
 const origin="https://portal.example"
 post:=func(path,body string,cookie *http.Cookie,want int)*httptest.ResponseRecorder{
  t.Helper();req:=httptest.NewRequest(http.MethodPost,origin+path,strings.NewReader(body))
  req.Header.Set("Origin",origin);req.Header.Set("Content-Type","application/json")
  if cookie!=nil{req.AddCookie(cookie)}
  w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
  if w.Code!=want{t.Fatalf("%s: expected %d got %d",path,want,w.Code)}
  return w
 }
 cookie:=post("/api/setup",`{"username":"operator","password":"test-password-only","token":"fixture-installation-token-only"}`,nil,200).Result().Cookies()[0]
 manual:=strings.Repeat("c",64)
 c:=onboardingConfig{URL:"https://router.example.local:8443",Source:"192.168.190.201",Username:"jekitik-lab",Password:manual}
 raw,_:=json.Marshal(c)
 w:=post("/api/onboarding/generate",string(raw),cookie,200)
 if strings.Contains(w.Body.String(),manual){t.Fatal("manual password echoed")}
 stored,err:=readOnboarding(dir,"router-pending.json")
 if err!=nil||!stored.Manual||stored.Password!=manual||stored.Username!=c.Username{t.Fatal("manual config not staged")}
 c.Password="";raw,_=json.Marshal(c)
 post("/api/onboarding/generate",string(raw),cookie,409)
 if _,err=os.Stat(filepath.Join(dir,"router-connection.json"));!errors.Is(err,os.ErrNotExist){t.Fatal("untested credential promoted")}
}

func TestDefaultRESTURLIsOnlyAnAuthenticatedHint(t *testing.T) {
 t.Setenv("JEKITIK_DEFAULT_REST_URL"," https://router.example.local:8443 ")
 if defaultRESTURL()!="https://router.example.local:8443"{t.Fatal("valid hint not accepted")}
 for _,bad:=range []string{"","https://[networkRouterIP]","http://router","https://user:pass@router","https://router/rest","https://router:99999","https://router?token=x","https://router#secret",strings.Repeat("x",513)}{
  t.Setenv("JEKITIK_DEFAULT_REST_URL",bad)
  if defaultRESTURL()!=""{t.Fatal("invalid hint accepted")}
 }
 t.Setenv("JEKITIK_DEFAULT_REST_URL","https://router.example.local:8443")
 dir:=t.TempDir()
 db,err:=openDatabase(dir);if err!=nil{t.Fatal(err)};defer db.Close()
 inv,err:=configuredInventory(db,nil);if err!=nil{t.Fatal(err)}
 app:=&application{db:db,secure:true,dataDir:dir,inventory:inv,bootstrap:"fixture-installation-token-only",attempts:make(chan struct{},1)}
 handler:=app.handler()
 get:=func(cookie *http.Cookie)*httptest.ResponseRecorder{
  req:=httptest.NewRequest(http.MethodGet,"https://portal.example/api/onboarding/defaults",nil)
  if cookie!=nil{req.AddCookie(cookie)}
  w:=httptest.NewRecorder();handler.ServeHTTP(w,req);return w
 }
 if w:=get(nil);w.Code!=401||strings.Contains(w.Body.String(),"router.example.local"){t.Fatal("unauthenticated hint exposed")}
 req:=httptest.NewRequest(http.MethodPost,"https://portal.example/api/setup",strings.NewReader(`{"username":"operator","password":"test-password-only","token":"fixture-installation-token-only"}`))
 req.Header.Set("Origin","https://portal.example");req.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
 if w.Code!=200{t.Fatal("setup failed")}
 cookie:=w.Result().Cookies()[0]
 w=get(cookie)
 var output map[string]string
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&output)!=nil||output["url"]!="https://router.example.local:8443"||len(output)!=1||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("hint response invalid")}
 if app.router!=nil{t.Fatal("hint activated a connection")}
 for _,file:=range []string{"router-pending.json","router-connection.json"}{if _,err:=os.Stat(filepath.Join(dir,file));!errors.Is(err,os.ErrNotExist){t.Fatal("hint wrote connection files")}}
 app.router=&router{}
 w=get(cookie)
 if w.Code!=200||!strings.Contains(w.Body.String(),`"url":""`){t.Fatal("hint overrides an existing connection")}
}

func TestPrivateConnectIPAndReset(t *testing.T){
 c:=onboardingConfig{URL:"https://router.example.local:8443",ConnectIP:"192.168.190.193",Source:"192.168.190.196",Username:"jekitik-lab",Password:strings.Repeat("d",64)}
 candidate,err:=onboardingRouter(c);if err!=nil{t.Fatal(err)}
 tr:=candidate.client.Transport.(*http.Transport)
 if tr.TLSClientConfig.InsecureSkipVerify || tr.TLSClientConfig.ServerName!=""{t.Fatal("TLS hostname validation changed")}
 if _,err:=tr.DialContext(context.Background(),"tcp","other.example.local:8443");!errors.Is(err,errPrivateDNS){t.Fatal("alternate host accepted")}
 for _,bad:=range []string{"1.1.1.1","127.0.0.1","169.254.1.1","::1","192.168.1.1:443"}{b:=c;b.ConnectIP=bad;if validateOnboarding(b)==nil{t.Fatal("nonprivate or malformed IP accepted")}}
 dir:=t.TempDir()
 db,err:=openDatabase(dir);if err!=nil{t.Fatal(err)};defer db.Close()
 inv,err:=configuredInventory(db,nil);if err!=nil{t.Fatal(err)}
 app:=&application{db:db,secure:true,dataDir:dir,inventory:inv,bootstrap:"fixture-installation-token-only",attempts:make(chan struct{},1)}
 handler:=app.handler()
 post:=func(path,body string,cookie *http.Cookie,want int)*httptest.ResponseRecorder{
  t.Helper();req:=httptest.NewRequest(http.MethodPost,"https://portal.example"+path,strings.NewReader(body));req.Header.Set("Origin","https://portal.example");req.Header.Set("Content-Type","application/json")
  if cookie!=nil{req.AddCookie(cookie)}
  w:=httptest.NewRecorder();handler.ServeHTTP(w,req);if w.Code!=want{t.Fatalf("%s: want %d got %d",path,want,w.Code)};return w
 }
 cookie:=post("/api/setup",`{"username":"operator","password":"test-password-only","token":"fixture-installation-token-only"}`,nil,200).Result().Cookies()[0]
 raw,_:=json.Marshal(c);post("/api/onboarding/generate",string(raw),cookie,200)
 post("/api/onboarding/reset",`{"confirm":true}`,nil,401)
 post("/api/onboarding/reset",`{"confirm":false}`,cookie,400)
 if _,err:=readOnboarding(dir,"router-pending.json");err!=nil{t.Fatal("pending unexpectedly removed")}
 post("/api/onboarding/reset",`{"confirm":true}`,cookie,200)
 if _,err:=os.Stat(filepath.Join(dir,"router-pending.json"));!errors.Is(err,os.ErrNotExist){t.Fatal("pending remains")}
 if app.router!=nil{t.Fatal("reset configured router")}
 c.Password="";raw,_=json.Marshal(c)
 post("/api/onboarding/generate",string(raw),cookie,200)
 pending,err:=readOnboarding(dir,"router-pending.json");if err!=nil||pending.Manual||pending.ConnectIP!=c.ConnectIP{t.Fatal("new script not staged")}
}
