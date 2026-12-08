package accesscontrol

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestRouterOSScopedOperations(t *testing.T) {
	owner := "0123456789abcdef0123456789abcdef"
	row := []listRecord{}
	var writes int
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rest/ipv6/firewall/address-list" && r.Method == "GET" {
			json.NewEncoder(w).Encode([]listRecord{})
			return
		}
		switch r.Method {
		case "GET":
			if r.URL.Query().Get("comment") != "jekitik:"+owner || r.URL.Query().Get("list") != blockedList {
				t.Error("unscoped request")
			}
			json.NewEncoder(w).Encode(row)
		case "PUT":
			var v map[string]string
			if json.NewDecoder(r.Body).Decode(&v) != nil || v["comment"] != "jekitik:"+owner || v["list"] != blockedList {
				t.Error("invalid write")
			}
			ttl, err := time.ParseDuration(v["timeout"])
			if err != nil || ttl <= 0 || ttl > 5*time.Minute {
				t.Fatal("timeout ausente ou fora da janela", v["timeout"])
			}
			row = []listRecord{{"*1", v["list"], v["address"], v["comment"]}}
			writes++
		case "DELETE":
			if r.URL.Path != "/rest/ip/firewall/address-list/*1" {
				t.Error(r.URL.Path)
			}
			row = []listRecord{}
			writes++
		default:
			t.Error("unexpected method")
		}
	}))
	defer server.Close()
	client, err := NewRouterLists(server.URL, "fixture", "fixture", *server.Client())
	if err != nil {
		t.Fatal(err)
	}
	ip := netip.MustParseAddr("192.0.2.2")
	for _, present := range []bool{true, true, false, false} {
		if err := client.Set(t.Context(), owner, ip, present); err != nil {
			t.Fatal(err)
		}
	}
	if writes != 2 {
		t.Fatal(writes)
	}
	client.expires = time.Now().Add(-time.Second)
	if client.Set(t.Context(), owner, ip, true) == nil || writes != 2 {
		t.Fatal("entrada criada após expiração")
	}
	row = []listRecord{{"*2", blockedList, ip.String(), "someone else"}}
	if err := client.Set(t.Context(), owner, ip, false); err == nil || writes != 2 {
		t.Fatal("foreign entry accepted")
	}
}
