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
