package main

import (
 "context"
 "errors"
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
