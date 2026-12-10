package main

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"

	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type observation struct {
	PreviousWiFi   *wifiObservation `json:"previousWiFi,omitempty"`
	WiFi           *wifiObservation `json:"wifi,omitempty"`
	Hostname       string           `json:"hostname"`
	Vendor         string           `json:"vendor"`
	VendorEvidence string           `json:"vendorEvidence,omitempty"`
	KindEvidence   string           `json:"kindEvidence,omitempty"`
	Kind           string           `json:"kind"`
	Confidence     string           `json:"confidence"`
	Private        bool             `json:"private"`
	Addresses      []string         `json:"addresses"`
	Interfaces     []string         `json:"interfaces"`
	SSIDs          []string         `json:"ssids"`
	VLANs          []string         `json:"vlans"`
}

type deviceOverrides struct {
	Name   string `json:"name"`
	Vendor string `json:"vendor"`
	Kind   string `json:"kind"`
	Icon   string `json:"icon"`
	Model  string `json:"model,omitempty"`
	Notes  string `json:"notes,omitempty"`
}

type device struct {
	ID                 string    `json:"id"`
	MAC                string    `json:"mac"`
	FirstSeen          time.Time `json:"firstSeen"`
	FirstSeenEstimated bool      `json:"firstSeenEstimated"`
	observation
	Overrides deviceOverrides `json:"overrides"`
	Online    bool            `json:"online"`
	LastSeen  time.Time       `json:"lastSeen"`
}

type inventory struct {
	db         *sql.DB
	router     *router
	managed    map[string]bool
	oui        map[string]string
	mu         sync.RWMutex
	state      string
	lastSync   time.Time
	collecting sync.Mutex
	active     atomic.Bool
	nextPoll   atomic.Int64
	wake       chan struct{}
	scope      atomic.Int64
	setupMu    sync.Mutex
}

func configuredInventory(db *sql.DB, router *router) (*inventory, error) {
	i := &inventory{db: db, router: router, managed: map[string]bool{}, state: "unconfigured", wake: make(chan struct{}, 1)}
	for name := range strings.SplitSeq(os.Getenv("JEKITIK_MANAGED_INTERFACES"), ",") {
		if name = strings.TrimSpace(name); name != "" {
			i.managed[name] = true
		}
	}
	rows, err := db.Query("SELECT name, enabled FROM monitored_interfaces")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var enabled bool
		if err := rows.Scan(&name, &enabled); err != nil {
			return nil, err
		}
		if enabled {
			i.managed[name] = true
		} else {
			delete(i.managed, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	i.scope.Store(int64(len(i.managed)))
	i.oui = map[string]string{}
	for _, key := range []string{"JEKITIK_OUI_CSV", "JEKITIK_OUI_MAM_CSV", "JEKITIK_OUI_MAS_CSV"} {
		if path := os.Getenv(key); path != "" {
			file, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			entries, err := readOUI(file)
			file.Close()
			if err != nil {
				return nil, err
			}
			for prefix, vendor := range entries {
				if old, exists := i.oui[prefix]; exists && old != vendor {
					return nil, errors.New("atribuições OUI conflitantes")
				}
				i.oui[prefix] = vendor
			}
		}
	}
	return i, nil
}

func readOUI(input io.Reader) (map[string]string, error) {
	const maxSize = 16 << 20
	limited := &io.LimitedReader{R: input, N: maxSize + 1}
	rows := csv.NewReader(limited)
	header, err := rows.Read()
	if err != nil {
		return nil, err
	}
	assignment := slices.Index(header, "Assignment")
	vendor := slices.Index(header, "Organization Name")
	if assignment < 0 || vendor < 0 {
		return nil, errors.New("CSV OUI precisa de Assignment e Organization Name")
	}
	result := map[string]string{}
	for {
		row, err := rows.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		prefix := strings.ToUpper(strings.TrimSpace(row[assignment]))
		if len(prefix) == 6 || len(prefix) == 7 || len(prefix) == 9 {
			padded := prefix
			if len(padded)%2 != 0 {
				padded += "0"
			}
			if decoded, err := hex.DecodeString(padded); err == nil && decoded[0]&3 == 0 {
				name := strings.TrimSpace(row[vendor])
				if name == "" || len(name) > 256 {
					continue
				}
				if old, exists := result[prefix]; exists && old != name {
					return nil, errors.New("atribuições OUI conflitantes")
				}
				result[prefix] = name
			}
		}
	}
	if limited.N <= 0 {
		return nil, errors.New("CSV OUI excede o limite de 16 MiB")
	}
	return result, nil
}

func (i *inventory) poll(ctx context.Context) {
	if i.router == nil {
		return
	}
	startupRetries := 0
	for ctx.Err() == nil {
		i.syncOnce(ctx)
		i.mu.RLock()
		state := i.state
		i.mu.RUnlock()
		delay := time.Minute
		if startupRetries < 2 && (state == "error" || state == "partial") {
			delay = time.Duration(2<<startupRetries) * time.Second
			startupRetries++
		} else {
			startupRetries = 2
		}
		i.nextPoll.Store(time.Now().Add(delay).UnixMilli())
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		case <-i.wake:
			timer.Stop()
		}
	}

}

type discoverySource struct {
	path, properties string
}

func (i *inventory) discover(ctx context.Context, metrics ...*syncReport) (map[string]observation, bool, error) {
	sources := []discoverySource{
		{"ip/dhcp-server", "name,interface"},
		{"interface/vlan", "name,vlan-id"},
		{"ip/dhcp-server/lease", "active-address,active-mac-address,active-server,server,host-name,status"},
		{"ip/arp", "address,mac-address,interface,status,complete,invalid,dynamic"},
		{"ipv6/neighbor", "address,mac-address,interface,status"},
		{"interface/wifi/registration-table", "mac-address,interface,ssid,band,signal,tx-rate,rx-rate,uptime,vlan-id"},
		{"caps-man/registration-table", "mac-address,interface,ssid,rx-signal,tx-rate,rx-rate,uptime,vlan-id"},
		{"interface/wireless/registration-table", "mac-address,interface,signal-strength,tx-rate,rx-rate,uptime"},
		{"interface/wifi", "name,cap,master-interface,datapath.vlan-id,datapath,configuration.ssid"},
		{"interface/wifi/datapath", "name,vlan-id"},
		{"interface/bridge/host", "mac-address,on-interface,vid,local"},
		{"caps-man/interface", "name,current-channel,configuration.ssid,datapath.vlan-id"},
		{"interface/wireless", "name,ssid"},
	}
	results := make([][]map[string]string, len(sources))
	failures := make([]error, len(sources))
	times := make([]endpointMetric, len(sources))
	var group sync.WaitGroup
	for index, source := range sources {
		group.Go(func() {
			start := time.Now()
			results[index], failures[index] = i.router.read(ctx, "/rest/"+source.path, source.properties)
			times[index] = endpointMetric{source.path, time.Since(start).Milliseconds(), endpointResult(failures[index])}
		})
	}
	group.Wait()
	if len(metrics) > 0 {
		metrics[0].Endpoints = times
	}
	if !slices.ContainsFunc(failures[2:8], func(e error) bool { return e == nil }) {
		return nil, false, errors.New("fontes de inventário indisponíveis")
	}
	servers, vlans := map[string]string{}, map[string]string{}
	for _, row := range results[0] {
		servers[row["name"]] = row["interface"]
	}
	for _, row := range results[1] {
		vlans[row["name"]] = row["vlan-id"]
	}
	devices := map[string]observation{}
	collect := func(mac, iface, address, hostname, ssid string) {
		hardware, err := net.ParseMAC(mac)
		if !i.managed[iface] || err != nil || len(hardware) != 6 || hardware[0]&1 != 0 || hardware.String() == "00:00:00:00:00:00" {
			return
		}
		key := hardware.String()
		o, found := devices[key]
		if !found {
			o = observation{Private: hardware[0]&2 != 0, Confidence: "desconhecido", Addresses: []string{}, Interfaces: []string{}, VLANs: []string{}, SSIDs: []string{}}
			if !o.Private {
				o.Vendor, o.VendorEvidence = lookupOUI(i.oui, hardware)
				if o.Vendor != "" {
					o.Confidence = "provável"
				}
			}
		}
		if ip, err := netip.ParseAddr(address); err == nil && (ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast()) {
			o.Addresses = addUnique(o.Addresses, ip.String())
		}
		o.Interfaces = addUnique(o.Interfaces, iface)
		o.VLANs = addUnique(o.VLANs, vlans[iface])
		o.SSIDs = addUnique(o.SSIDs, strings.TrimSpace(ssid))
		if o.Hostname == "" {
			o.Hostname = strings.TrimSpace(hostname)
			if kind := hostnameKind(o.Hostname); kind != "" {
				o.Kind = kind
				o.KindEvidence = "hostname informado pelo DHCP; classificação provável"
				o.Confidence = "provável"
			}
		}
		devices[key] = o
	}
	for _, row := range results[2] {
		if row["status"] == "bound" {
			server := row["active-server"]
			if server == "" {
				server = row["server"]
			}
			collect(row["active-mac-address"], servers[server], row["active-address"], row["host-name"], "")
		}
	}
	for _, row := range results[3] {
		if row["invalid"] != "true" && (row["status"] == "reachable" || row["status"] == "" && row["complete"] == "true" && row["dynamic"] == "true") {
			collect(row["mac-address"], row["interface"], row["address"], "", "")
		}
	}
	for _, row := range results[4] {
		if row["status"] == "reachable" {
			collect(row["mac-address"], row["interface"], row["address"], "", "")
		}
	}
	// CAPsMAN radio names differ from routed VLAN interface names. Resolve
	// the effective VLAN before testing the administrator's monitored scope.
	applyRadioContext(results[5:8], results[8:])
	for index := 5; index < 8; index++ {
		for _, row := range results[index] {
			iface := monitoredWiFiInterface(row, i.managed, vlans)
			if iface != "" {
				collect(row["mac-address"], iface, "", "", "")
			}
		}
	}
	counts := enrichWiFi(devices, results[5:8], time.Now().UTC())
	if len(metrics) > 0 {
		metrics[0].WiFi = counts
	}
	partial := slices.ContainsFunc(failures[:5], func(err error) bool { return err != nil })
	return devices, partial, nil
}

func hostnameKind(name string) string {
	first, _, _ := strings.Cut(strings.ToLower(name), ".")
	for _, kind := range []string{"iphone", "ipad", "macbook", "imac", "android", "samsung", "motorola", "xiaomi", "windows10", "windows11", "macos", "linux", "desktop", "notebook", "printer", "server", "camera", "iot", "router", "switch", "xbox", "playstation", "nintendo", "appletv", "smarttv", "echo", "alexa", "nest", "nvr", "dvr", "accesspoint", "bulb", "plug", "raspberrypi", "vm"} {
		if first == kind || strings.HasPrefix(first, kind+"-") {
			return kind
		}
	}
	return ""
}

func addUnique(values []string, value string) []string {
	if value == "" || slices.Contains(values, value) {
		return values
	}
	return append(values, value)
}

// Partial collection gives positive presence evidence only. Retain last-known
// attributes not returned by a failed source; no offline transitions.
func mergePartialObservation(old, fresh observation) observation {
	for _, v := range old.Addresses {
		fresh.Addresses = addUnique(fresh.Addresses, v)
	}
	for _, v := range old.Interfaces {
		fresh.Interfaces = addUnique(fresh.Interfaces, v)
	}
	for _, v := range old.VLANs {
		fresh.VLANs = addUnique(fresh.VLANs, v)
	}
	for _, v := range old.SSIDs {
		fresh.SSIDs = addUnique(fresh.SSIDs, v)
	}
	if fresh.Hostname == "" {
		fresh.Hostname = old.Hostname
	}
	if fresh.Vendor == "" {
		fresh.Vendor = old.Vendor
		fresh.VendorEvidence = old.VendorEvidence
	}
	if fresh.Kind == "" {
		fresh.Kind = old.Kind
		fresh.KindEvidence = old.KindEvidence
	}
	if fresh.Confidence == "" || fresh.Confidence == "desconhecido" {
		fresh.Confidence = old.Confidence
	}
	if fresh.WiFi == nil {
		fresh.WiFi = old.WiFi
	}
	return fresh
}

func (i *inventory) save(ctx context.Context, rows map[string]observation, complete bool, now time.Time, metrics ...*syncReport) error {
	tx, err := i.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var before int
	if len(metrics) > 0 {
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM devices").Scan(&before); err != nil {
			return err
		}
	}
	if complete {
		if _, err := tx.ExecContext(ctx, "UPDATE devices SET online=0 WHERE online=1 AND last_seen < ?", now.Add(-3*time.Minute).Unix()); err != nil {
			return err
		}
	}
	for mac, record := range rows {
		if !complete {
			var oldRaw []byte
			e := tx.QueryRowContext(ctx, "SELECT observed FROM devices WHERE mac=?", mac).Scan(&oldRaw)
			if e == nil {
				var old observation
				if e = json.Unmarshal(oldRaw, &old); e != nil {
					return e
				}
				record = mergePartialObservation(old, record)
			} else if !errors.Is(e, sql.ErrNoRows) {
				return e
			}
		}
		slices.Sort(record.Addresses)
		slices.Sort(record.Interfaces)
		slices.Sort(record.VLANs)
		slices.Sort(record.SSIDs)
		raw, err := json.Marshal(record)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO devices(mac,observed,last_seen,online) VALUES(?,?,?,1)
  ON CONFLICT(mac) DO UPDATE SET observed=json_patch(excluded.observed,
 CASE WHEN json_extract(devices.observed,'$.wifi') IS NOT NULL AND
 (json_extract(devices.observed,'$.wifi.Radio') IS NOT json_extract(excluded.observed,'$.wifi.Radio')
 OR json_extract(devices.observed,'$.wifi.SSID') IS NOT json_extract(excluded.observed,'$.wifi.SSID'))
 THEN json_object('previousWiFi',json_extract(devices.observed,'$.wifi'))
 ELSE json_object('previousWiFi',json_extract(devices.observed,'$.previousWiFi')) END),
 last_seen=excluded.last_seen,online=1`, mac, raw, now.Unix()); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO device_identity(mac,first_seen)
 SELECT mac,last_seen FROM devices WHERE last_seen=?`, now.Unix()); err != nil {
		return err
	}
	if len(metrics) > 0 {
		var after int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*),COALESCE(SUM(online=0),0) FROM devices").Scan(&after, &metrics[0].Offline); err != nil {
			return err
		}
		metrics[0].New = after - before
		metrics[0].Updated = len(rows) - metrics[0].New
	}
	return tx.Commit()
}

func (a *application) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.username(r) == "" {
			respond(w, 401, map[string]string{"error": "Entre com a conta administrativa."})
			return
		}
		next(w, r)
	}
}

func (a *application) listDevices(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.QueryContext(r.Context(), `SELECT d.mac,observed,last_seen,online,overrides,i.id,i.first_seen,i.first_seen_estimated FROM devices d JOIN device_identity i ON i.mac=d.mac ORDER BY d.mac`)
	if err != nil {
		deviceDBError(w)
		return
	}
	defer rows.Close()
	devices := []device{}
	for rows.Next() {
		var d device
		var seen, firstSeen int64
		var observed, overrides []byte
		if err := rows.Scan(&d.MAC, &observed, &seen, &d.Online, &overrides, &d.ID, &firstSeen, &d.FirstSeenEstimated); err != nil {
			deviceDBError(w)
			return
		}
		if json.Unmarshal(observed, &d.observation) != nil || json.Unmarshal(overrides, &d.Overrides) != nil {
			deviceDBError(w)
			return
		}
		d.LastSeen = time.Unix(seen, 0).UTC()
		d.FirstSeen = time.Unix(firstSeen, 0).UTC()
		if d.SSIDs == nil {
			d.SSIDs = []string{}
		}
		if d.Overrides.Kind != "" || d.Overrides.Vendor != "" || d.Overrides.Model != "" || d.Overrides.Icon != "" || d.Overrides.Name != "" {
			d.Confidence = "confirmado pelo administrador"
		}
		devices = append(devices, d)
	}
	if rows.Err() != nil {
		deviceDBError(w)
		return
	}
	state := "unconfigured"
	var lastSync time.Time
	if a.inventory != nil {
		a.inventory.mu.RLock()
		state, lastSync = a.inventory.state, a.inventory.lastSync
		a.inventory.mu.RUnlock()
	}
	respond(w, 200, map[string]any{"devices": devices, "state": state, "lastSync": lastSync})
}

func (a *application) updateDevice(w http.ResponseWriter, r *http.Request) {
	var input deviceOverrides
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]string{"error": "Identificação inválida."})
		return
	}
	for _, field := range []*string{&input.Name, &input.Vendor, &input.Kind, &input.Icon, &input.Model, &input.Notes} {
		*field = strings.TrimSpace(*field)
		if len(*field) > 120 {
			respond(w, 400, map[string]string{"error": "Use até 120 bytes por campo."})
			return
		}
	}
	raw, err := json.Marshal(input)
	if err != nil {
		deviceDBError(w)
		return
	}
	result, err := a.db.ExecContext(r.Context(), "UPDATE devices SET overrides=? WHERE mac=? OR mac=(SELECT mac FROM device_identity WHERE id=?)", raw, r.PathValue("key"), r.PathValue("key"))
	if err != nil {
		deviceDBError(w)
		return
	}
	modified, err := result.RowsAffected()
	if err != nil {
		deviceDBError(w)
		return
	}
	if modified == 0 {
		respond(w, 404, map[string]string{"error": "Dispositivo não encontrado."})
		return
	}
	respond(w, 200, input)
}

func deviceDBError(w http.ResponseWriter) {
	respond(w, 500, map[string]string{"error": "Inventário indisponível."})
}

func lookupOUI(base map[string]string, hardware net.HardwareAddr) (string, string) {
	if len(hardware) != 6 || hardware[0]&3 != 0 {
		return "", ""
	}
	key := strings.ToUpper(hex.EncodeToString(hardware))
	for _, n := range []int{9, 7, 6} {
		if vendor := base[key[:n]]; vendor != "" {
			return vendor, "IEEE " + map[int]string{9: "MA-S /36", 7: "MA-M /28", 6: "MA-L /24"}[n] + " — titular da interface, não necessariamente marca do equipamento"
		}
	}
	return "", ""
}
