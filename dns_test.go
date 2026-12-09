package main
import("testing";"strings";"net";"context")
func TestDNSClassificationAndPolicy(t *testing.T){
 for _, bad:=range []string{"https://youtube.com","a..b","-a.com","1.2.3.4","*.example.com","a.com;cmd"}{if _,e:=normalizeDomain(bad);e==nil{t.Fatal("invalid domain accepted")}}
 d,e:=normalizeDomain("  Music.YouTube.com. ");if e!=nil||classifyDomain(d).App!="YouTube"{t.Fatal("normalization failed")}
 if classifyDomain("notyoutube.com").App!=""||classifyDomain("youtube.com.example.org").App!=""{t.Fatal("false suffix match")}
 if classifyDomain("teams.microsoft.com").App!="Teams"{t.Fatal("longest match failed")}
 rules:=[]dnsRule{{"category","Streaming de vídeo","block"},{"domain",d,"allow"}}
 if decision,_:=evaluateDNS(classifyDomain(d),rules);decision!="allow"{t.Fatal("allow exception did not win")}
 if decision,_:=evaluateDNS(classifyDomain("www.youtube.com"),rules);decision!="block"{t.Fatal("category block missing")}
 rows,e:=cacheDomains([]map[string]string{{"name":"a.example.com"},{"name":"A.example.com."},{"name":"a..bad"}});if e!=nil||len(rows)!=1{t.Fatal("cache deduplication")}
 if !readAllowed("/rest/ip/dns/cache","name")||readAllowed("/rest/ip/dns/cache/flush","name"){t.Fatal("unsafe DNS path")}
}
func TestOUILongestPrefix(t *testing.T){
 csv:="Registry,Assignment,Organization Name\nMA-L,001122,Large\nMA-M,0011223,Medium\nMA-S,001122345,Small\nMA-L,021122,Private\n"
 base,e:=readOUI(strings.NewReader(csv));if e!=nil{t.Fatal(e)}
 for addr,want:=range map[string]string{"00:11:22:34:50:00":"Small","00:11:22:3f:00:00":"Medium","00:11:22:99:00:00":"Large","02:11:22:34:50:00":""}{m,_:=net.ParseMAC(addr);v,_:=lookupOUI(base,m);if v!=want{t.Fatalf("%s: %s",addr,v)}}
}
func TestDNSDatabase(t *testing.T){
 db,e:=openDatabase(t.TempDir());if e!=nil{t.Fatal(e)};defer db.Close()
 rules,e:=getDNSRules(context.Background(),db);if e!=nil||len(rules)!=0{t.Fatal("new DNS schema")}
 if _,e=db.Exec("INSERT INTO dns_rules VALUES('domain','test.example','block')");e!=nil{t.Fatal(e)}
 rules,e=getDNSRules(context.Background(),db);if e!=nil||len(rules)!=1{t.Fatal("DNS persistence")}
}
