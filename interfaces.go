package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/netip"
)

type monitoredInterface struct {
	Name    string   `json:"name"`
	Comment string   `json:"comment"`
	Type    string   `json:"type"`
	VLAN    string   `json:"vlan"`
	IPv4    []string `json:"ipv4"`
	IPv6    []string `json:"ipv6"`
	Devices int      `json:"devices"`
	Enabled bool     `json:"enabled"`
}

func (a *application) interfaces(w http.ResponseWriter, r *http.Request) {
	if a.router == nil || a.inventory == nil {
		respond(w, 503, map[string]string{"error": "Integração RouterOS não configurada."})
		return
	}
	ctx := r.Context()
	rows, err := a.router.read(ctx, "/rest/interface", "name,type,comment,dynamic")
	if err != nil {
		respond(w, 502, map[string]string{"error": "Falha ao consultar interfaces."})
		return
	}
	byName := map[string]*monitoredInterface{}
	result := make([]*monitoredInterface, 0, len(rows))
	for _, row := range rows {
		// Dynamic RouterOS interfaces (including provisioned CAPsMAN radios)
		// are auxiliary discovery sources, not selectable configuration entries.
		if row["dynamic"] == "true" || row["dynamic"] == "yes" {
			continue
		}
		item := &monitoredInterface{Name: row["name"], Comment: row["comment"], Type: row["type"]}
		byName[item.Name] = item
		result = append(result, item)
	}
	i := a.inventory
	if r.Method == http.MethodPost {
		var change struct {
			Name    string
			Enabled *bool
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF || byName[change.Name] == nil || change.Enabled == nil {
			respond(w, 400, map[string]string{"error": "Seleção inválida."})
			return
		}
		i.mu.Lock()
		defer i.mu.Unlock()
		tx, err := a.db.BeginTx(ctx, nil)
		if err != nil {
			deviceDBError(w)
			return
		}
		defer tx.Rollback()
		_, err = tx.ExecContext(ctx, "INSERT INTO monitored_interfaces(name,enabled) VALUES(?,?) ON CONFLICT(name) DO UPDATE SET enabled=excluded.enabled", change.Name, *change.Enabled)
		if err == nil && i.managed[change.Name] != *change.Enabled {
			_, err = tx.ExecContext(ctx, "UPDATE inventory_setup SET started_at=0 WHERE id=1 AND completed=0")
		}
		if err == nil {
			err = tx.Commit()
		}

		if err != nil {
			deviceDBError(w)
			return
		}
		if *change.Enabled {
			i.managed[change.Name] = true
		} else {
			delete(i.managed, change.Name)
		}
		i.scope.Store(int64(len(i.managed)))
		respond(w, 200, map[string]bool{"enabled": *change.Enabled})
		return
	}
	warnings := []string{}
	for _, source := range []discoverySource{{"interface/vlan", "name,vlan-id"}, {"ip/address", "interface,address"}, {"ipv6/address", "interface,address"}} {
		details, err := a.router.read(ctx, "/rest/"+source.path, source.properties)
		if err != nil {
			warnings = append(warnings, source.path)
			continue
		}
		for _, d := range details {
			if source.path == "interface/vlan" {
				if item := byName[d["name"]]; item != nil {
					item.VLAN = d["vlan-id"]
				}
				continue
			}
			item := byName[d["interface"]]
			prefix, err := netip.ParsePrefix(d["address"])
			if err != nil || item == nil {
				continue
			}
			subnet := prefix.Masked().String()
			if prefix.Addr().Is4() {
				item.IPv4 = addUnique(item.IPv4, subnet)
			} else {
				item.IPv6 = addUnique(item.IPv6, subnet)
			}
		}
	}
	counts, err := a.db.QueryContext(ctx, `SELECT j.value,count(DISTINCT d.mac) FROM devices d,json_each(d.observed,'$.interfaces') j GROUP BY j.value`)
	if err != nil {
		deviceDBError(w)
		return
	}
	defer counts.Close()
	for counts.Next() {
		var name string
		var n int
		if counts.Scan(&name, &n) != nil {
			deviceDBError(w)
			return
		}
		if item := byName[name]; item != nil {
			item.Devices = n
		}
	}
	if counts.Err() != nil {
		deviceDBError(w)
		return
	}
	counts.Close()
	i.mu.RLock()
	for _, item := range result {
		item.Enabled = i.managed[item.Name]
	}
	i.mu.RUnlock()
	respond(w, 200, map[string]any{"interfaces": result, "unavailable": warnings})
}
