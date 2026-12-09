package main

import (
	"net"
	"slices"
	"strings"
	"time"
)

type wifiObservation struct {
	Radio, AP, SSID, Frequency, Band, Signal, TX, RX, Uptime string
	Seen                                                     time.Time
}

type wifiCounts struct{ Records, Matched, Enriched, Ambiguous, Outside, Duplicates int }

func enrichWiFi(devices map[string]observation, tables [][]map[string]string, now time.Time) wifiCounts {
	groups := map[string][]wifiObservation{}
	var count wifiCounts
	for _, table := range tables {
		for _, row := range table {
			count.Records++
			mac, err := net.ParseMAC(row["mac-address"])
			if err != nil {
				count.Outside++
				continue
			}
			id := mac.String()
			device, ok := devices[id]
			if !ok {
				count.Outside++
				continue
			}
			vid := row["vlan-id"]
			if vid != "" && len(device.VLANs) > 0 && !slices.Contains(device.VLANs, vid) {
				count.Outside++
				continue
			}
			count.Matched++
			if len(device.VLANs) > 1 && vid == "" && !slices.Contains(device.Interfaces, row["interface"]) {
				count.Ambiguous++
				continue
			}
			signal := row["signal"]
			if signal == "" {
				signal = row["signal-strength"]
			}
			w := wifiObservation{Radio: row["interface"], SSID: strings.TrimSpace(row["ssid"]), AP: row["ap-name"], Frequency: row["frequency"], Band: row["band"], Signal: signal, TX: row["tx-rate"], RX: row["rx-rate"], Uptime: row["uptime"], Seen: now}
			if slices.Contains(groups[id], w) {
				count.Duplicates++
				continue
			}
			groups[id] = append(groups[id], w)
		}
	}
	for id, records := range groups {
		d := devices[id]
		if len(records) != 1 {
			count.Ambiguous += len(records)
			continue
		}
		d.WiFi = &records[0]
		d.SSIDs = addUnique(d.SSIDs, records[0].SSID)
		devices[id] = d
		if records[0].SSID != "" || records[0].Radio != "" {
			count.Enriched++
		}
	}
	return count
}

// Only request non-secret radio settings. A configured frequency range cannot
// establish an active frequency; only the current CAPsMAN channel qualifies.
func applyRadioContext(tables, context [][]map[string]string) {
	radios := map[string]map[string]string{}
	profiles := map[string]string{}
	for _, p := range context[1] {
		profiles[p["name"]] = p["vlan-id"]
	}
	for _, r := range context[0] {
		radios[r["name"]] = r
	}
	bridges := map[string][]string{}
	for _, h := range context[2] {
		if h["local"] == "true" || h["vid"] == "" || h["vid"] == "0" {
			continue
		}
		mac, err := net.ParseMAC(h["mac-address"])
		if err != nil {
			continue
		}
		k := mac.String() + "/" + h["on-interface"]
		bridges[k] = addUnique(bridges[k], h["vid"])
	}
	legacy := map[string]map[string]string{}
	for _, r := range context[3] {
		legacy[r["name"]] = r
	}
	wireless := map[string]string{}
	for _, r := range context[4] {
		wireless[r["name"]] = r["ssid"]
	}
	for index, table := range tables {
		for _, w := range table {
			r := radios[w["interface"]]
			switch index {
			case 0:
				w["ap-name"] = r["cap"]
				if w["ap-name"] == "" {
					w["ap-name"] = radios[r["master-interface"]]["cap"]
				}
				if w["vlan-id"] == "" {
					w["vlan-id"] = r["datapath.vlan-id"]
					if w["vlan-id"] == "" {
						w["vlan-id"] = profiles[r["datapath"]]
					}
				}
			case 1:
				r = legacy[w["interface"]]
				w["frequency"], _, _ = strings.Cut(r["current-channel"], "/")
				w["signal"] = w["rx-signal"]
			case 2:
				if w["ssid"] == "" {
					w["ssid"] = wireless[w["interface"]]
				}
			}
			if w["ssid"] == "" && index != 2 {
				w["ssid"] = r["configuration.ssid"]
			}
			mac, err := net.ParseMAC(w["mac-address"])
			if err != nil {
				continue
			}
			vids := bridges[mac.String()+"/"+w["interface"]]
			if w["vlan-id"] == "" && len(vids) == 1 {
				w["vlan-id"] = vids[0]
			}
		}
	}
}

// Map an observed station to an explicitly monitored interface. VLAN IDs
// alone are ambiguous when reused on different trunks: fail closed in that
// case unless the actual radio is explicitly monitored. No VLAN selection
// is silently widened and DHCP/ARP are not prerequisites for Wi-Fi discovery.
func monitoredWiFiInterface(row map[string]string, managed map[string]bool, vlans map[string]string) string {
 radio:=row["interface"]
 if radio!="" && managed[radio] {return radio}
 vid:=row["vlan-id"]
 if vid=="" || vid=="0" {return ""}
 match:=""
 for name,id:=range vlans {
  if id!=vid {continue}
  if match!="" {return ""}
  match=name
 }
 if match!="" && managed[match] {return match}
 return ""
}
