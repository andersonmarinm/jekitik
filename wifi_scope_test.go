package main

import (
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestCAPsMANDynamicRadioDiscovery(t *testing.T) {
 stations:=[]map[string]string{}
 for n:=1;n<=61;n++{
  radio,ssid:="cap02-dynamic","WiFi.ITExpert.br"
  if n>14{radio,ssid="cap01-iot-dynamic","alexa.br"}
  stations=append(stations,map[string]string{"mac-address":fmt.Sprintf("02:00:00:00:00:%02x",n),"interface":radio,"ssid":ssid})
 }
 stations=append(stations,map[string]string{"mac-address":"02:00:00:00:01:01","interface":"cap-outside","ssid":"Outside"})
 stations=append(stations,map[string]string{"mac-address":"02:00:00:00:01:02","interface":"cap-unknown","ssid":"Unknown"})
 fixtures:=map[string][]map[string]string{
  "/rest/ip/dhcp-server":{{"name":"lan","interface":"vlan2"}},
  "/rest/interface/vlan":{{"name":"vlan2","vlan-id":"2"},{"name":"vlan5","vlan-id":"5"},{"name":"vlan9","vlan-id":"9"}},
  "/rest/ip/dhcp-server/lease":{{"active-server":"lan","active-address":"192.168.2.10","active-mac-address":"02:00:00:00:00:01","status":"bound"}},
  "/rest/ip/arp":{{"mac-address":"02:00:00:00:02:01","interface":"vlan2","status":"reachable","address":"192.168.2.20"}},
  "/rest/interface/wifi/registration-table":stations,
  "/rest/interface/wifi":{{"name":"cap02-dynamic","datapath.vlan-id":"2","configuration.ssid":"WiFi.ITExpert.br"},{"name":"cap01-iot-dynamic","datapath":"iot-profile","configuration.ssid":"alexa.br"},{"name":"cap-outside","datapath.vlan-id":"9"}},
  "/rest/interface/wifi/datapath":{{"name":"iot-profile","vlan-id":"5"}},
 }
 srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!=http.MethodGet{t.Error("RouterOS mutation attempted")}
  data:=fixtures[r.URL.Path];if data==nil{data=[]map[string]string{}}
  json.NewEncoder(w).Encode(data)
 }))
 defer srv.Close()
 db,err:=openDatabase(t.TempDir());if err!=nil{t.Fatal(err)};defer db.Close()
 i:=inventory{db:db,router:&router{endpoint:srv.URL,client:srv.Client()},managed:map[string]bool{"vlan2":true,"vlan5":true}}
 m:=syncReport{}
 rows,partial,err:=i.discover(t.Context(),&m)
 if err!=nil||partial||len(rows)!=62{t.Fatalf("inventory=%d partial=%v error=%v",len(rows),partial,err)}
 counts:=map[string]int{}
 for _,row:=range rows{for _,ssid:=range row.SSIDs{counts[ssid]++}}
 if counts["WiFi.ITExpert.br"]!=14||counts["alexa.br"]!=47||len(counts)!=2{t.Fatalf("unexpected SSID counts: %v",counts)}
 if m.WiFi.Records!=63||m.WiFi.Enriched!=61||m.WiFi.Outside!=2{t.Fatalf("unexpected WiFi metrics: %+v",m.WiFi)}
 if row:=rows["02:00:00:00:00:01"];len(row.Addresses)!=1||len(row.VLANs)!=1||row.VLANs[0]!="2"||row.WiFi==nil||row.WiFi.Radio!="cap02-dynamic"{t.Fatal("DHCP and WiFi identity were not merged")}
 if row:=rows["02:00:00:00:00:3d"];row.WiFi==nil||len(row.VLANs)!=1||row.VLANs[0]!="5"||len(row.Addresses)!=0{t.Fatal("station without DHCP/ARP not discovered")}
}

func TestWiFiScopeAmbiguousVLAN(t *testing.T) {
 row:=map[string]string{"interface":"dynamic-radio","vlan-id":"2"}
 vlans:=map[string]string{"vlan2":"2","different-trunk-vlan2":"2"}
 if monitoredWiFiInterface(row,map[string]bool{"vlan2":true},vlans)!=""{t.Fatal("ambiguous VLAN scope widened")}
 if monitoredWiFiInterface(row,map[string]bool{"dynamic-radio":true},vlans)!="dynamic-radio"{t.Fatal("explicit radio selection ignored")}
 if monitoredWiFiInterface(row,map[string]bool{"vlan5":true},map[string]string{"vlan2":"2","vlan5":"5"})!=""{t.Fatal("unselected VLAN included")}
}
