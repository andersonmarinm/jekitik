package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
)

type accessPolicy struct {
	ID      string     `json:"id"`
	Desired string     `json:"desired"`
	Applied string     `json:"applied"`
	Created time.Time  `json:"created"`
	Expires *time.Time `json:"expires"`
	Actor   string     `json:"actor"`
}

type accessPreview struct {
	Protected bool     `json:"protected"`
	IPv4      []string `json:"ipv4"`
	IPv6      []string `json:"ipv6"`
	Objects   []string `json:"objects"`
	Risks     []string `json:"risks"`
	Rollback  string   `json:"rollback"`
}

func protectedPrefixes(input string) ([]netip.Prefix, error) {
	var result []netip.Prefix
	for item := range strings.SplitSeq(input, ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(item)
		if err != nil || prefix.Addr().Is4In6() {
			return nil, errors.New("CIDR inválido em JEKITIK_PROTECTED_CIDRS")
		}
		result = append(result, prefix.Masked())
	}
	return result, nil
}

func previewAccess(addresses []string, protected ...netip.Prefix) accessPreview {
	p := accessPreview{
		IPv4: []string{}, IPv6: []string{}, Objects: []string{"JEKITIK-MANAGED", "JEKITIK-BLOCKED", "JEKITIK-PROTECTED", "JEKITIK-FORWARD"},
		Risks: []string{"Confirmar redes administrativas, infraestrutura protegida e interfaces WAN.",
			"Validar FastTrack, conexões existentes e separação entre tráfego local e internet.",
			"Revalidar o vínculo MAC/IP antes de qualquer aplicação."},
		Rollback: "Restaurar apenas os objetos Jekitik da revisão anterior e verificar IPv4, IPv6 e acesso administrativo.",
	}
	for _, raw := range addresses {
		ip, err := netip.ParseAddr(raw)
		if err != nil || !ip.IsGlobalUnicast() {
			continue
		}
		ip = ip.Unmap()
		if slices.ContainsFunc(protected, func(prefix netip.Prefix) bool { return prefix.Contains(ip) }) {
			p.Protected = true
		}
		if ip.Is4() {
			p.IPv4 = addUnique(p.IPv4, ip.String())
		} else {
			p.IPv6 = addUnique(p.IPv6, ip.String())
		}
	}
	return p
}

// Each run owns its in-memory address lists. It cannot call the RouterOS client.
type simulatedLists struct {
	IPv4 []string `json:"ipv4"`
	IPv6 []string `json:"ipv6"`
}

type listChange struct {
	Family  string `json:"family"`
	Address string `json:"address"`
	Add     bool   `json:"add"`
}

func listChanges(family string, before, target []string) []listChange {
	var changes []listChange
	for _, ip := range before {
		if !slices.Contains(target, ip) {
			changes = append(changes, listChange{family, ip, false})
		}
	}
	for _, ip := range target {
		if !slices.Contains(before, ip) {
			changes = append(changes, listChange{family, ip, true})
		}
	}
	return changes
}

func (s *simulatedLists) apply(change listChange) {
	list := &s.IPv4
	if change.Family == "ipv6" {
		list = &s.IPv6
	}
	if change.Add {
		*list = addUnique(*list, change.Address)
	} else {
		*list = slices.DeleteFunc(*list, func(ip string) bool { return ip == change.Address })
	}
}

func (s simulatedLists) clone() simulatedLists {
	return simulatedLists{IPv4: slices.Clone(s.IPv4), IPv6: slices.Clone(s.IPv6)}
}

type simulatedExecution struct {
	Changes             []listChange   `json:"changes"`
	Before              simulatedLists `json:"before"`
	After               simulatedLists `json:"after"`
	Restored            simulatedLists `json:"restored"`
	ExistingConnections string         `json:"existingConnections"`
	Reason              string         `json:"reason"`
}

func simulateRevision(entry accessPolicy, preview accessPreview, now time.Time) (simulatedLists, string) {
	empty := simulatedLists{IPv4: []string{}, IPv6: []string{}}
	switch {
	case entry.Expires != nil && !entry.Expires.After(now):
		return empty, "expired"
	case entry.Desired != "block":
		return empty, "released"
	case preview.Protected:
		return empty, "protected"
	default:
		return simulatedLists{IPv4: slices.Clone(preview.IPv4), IPv6: slices.Clone(preview.IPv6)}, "blocked"
	}
}

// Reconcile the last two requests against the current address snapshot. Rollback
// restores the simulated state captured before the current request.
func simulateExecution(history []accessPolicy, preview accessPreview, now time.Time) simulatedExecution {
	var prior, current accessPolicy
	if len(history) > 0 {
		current = history[0]
	}
	if len(history) > 1 {
		prior = history[1]
	}
	before, _ := simulateRevision(prior, preview, now)
	slices.Sort(before.IPv4)
	slices.Sort(before.IPv6)
	target, reason := simulateRevision(current, preview, now)
	changes := append(listChanges("ipv4", before.IPv4, target.IPv4), listChanges("ipv6", before.IPv6, target.IPv6)...)
	state := before.clone()
	for _, change := range changes {
		state.apply(change)
	}
	after := state.clone()
	for i := len(changes) - 1; i >= 0; i-- {
		undo := changes[i]
		undo.Add = !undo.Add
		state.apply(undo)
	}
	slices.Sort(state.IPv4)
	slices.Sort(state.IPv6)
	return simulatedExecution{Changes: changes, Before: before, After: after, Restored: state, Reason: reason,
		ExistingConnections: "preserved"}
}

var quickAccess = map[string]time.Duration{"15m": 15 * time.Minute, "30m": 30 * time.Minute, "1h": time.Hour, "2h": 2 * time.Hour, "4h": 4 * time.Hour}

func accessExpiry(desired, period string, custom *time.Time, now time.Time) (*time.Time, error) {
	var end time.Time
	switch {
	case desired == "default" || period == "indefinite":
		return nil, nil
	case period == "tomorrow":
		local, err := time.LoadLocation("America/Sao_Paulo")
		if err != nil {
			return nil, err
		}
		day := now.In(local)
		end = time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, local)
	case period == "custom" && custom != nil:
		end = *custom
	case quickAccess[period] > 0:
		end = now.Add(quickAccess[period])
	default:
		return nil, errors.New("selecione um período válido")
	}
	if !end.After(now) {
		return nil, errors.New("a expiração precisa estar no futuro")
	}
	end = end.UTC().Truncate(time.Second)
	if !end.After(now) {
		return nil, errors.New("a expiração precisa estar no futuro")
	}
	return &end, nil
}

func (a *application) access(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	var raw []byte
	err := a.db.QueryRowContext(ctx, `SELECT d.observed FROM devices d JOIN device_identity i ON i.mac=d.mac WHERE i.id=?`, id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		respond(w, 404, map[string]string{"error": "Dispositivo não encontrado."})
		return
	}
	var observed observation
	if err != nil || json.Unmarshal(raw, &observed) != nil {
		deviceDBError(w)
		return
	}
	now := time.Now().UTC()
	rules, err := a.protections(ctx)
	if err != nil {
		deviceDBError(w)
		return
	}
	prefixes := slices.Clone(a.protected)
	byID := false
	for _, rule := range rules {
		if rule.Kind == "device" && rule.Value == id {
			byID = true
		}
		if rule.Kind == "cidr" {
			prefix, err := netip.ParsePrefix(rule.Value)
			if err != nil {
				deviceDBError(w)
				return
			}
			prefixes = append(prefixes, prefix)
		}
	}
	if remote, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		ip := remote.Addr().Unmap()
		prefixes = append(prefixes, netip.PrefixFrom(ip, ip.BitLen()))
	}
	preview := previewAccess(observed.Addresses, prefixes...)
	preview.Protected = preview.Protected || byID
	if r.Method == http.MethodPost {
		var input struct {
			Desired, Period, RequestID string
			Until                      *time.Time
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF ||
			!slices.Contains([]string{"allow", "block", "default"}, input.Desired) ||
			len(input.RequestID) != 32 || strings.Trim(input.RequestID, "0123456789abcdef") != "" {
			respond(w, 400, map[string]string{"error": "Solicitação de simulação inválida."})
			return
		}
		if input.Desired == "block" && preview.Protected {
			respond(w, 409, map[string]string{"error": "Este dispositivo pertence a uma rede ou endereço protegido."})
			return
		}
		expires, err := accessExpiry(input.Desired, input.Period, input.Until, now)
		if err != nil {
			respond(w, 400, map[string]string{"error": err.Error()})
			return
		}
		var expiry any
		if expires != nil {
			expiry = expires.Unix()
		}
		actor := a.username(r)
		if actor == "" {
			respond(w, 401, map[string]string{"error": "Sessão expirada."})
			return
		}
		if err := a.recordPolicy(ctx, actor, id, input.RequestID, input.Desired, expiry, now, preview); err != nil {
			if errors.Is(err, errRequestConflict) {
				respond(w, 409, map[string]string{"error": "Identificador de operação já utilizado."})
				return
			}
			deviceDBError(w)
			return
		}
	}
	rows, err := a.db.QueryContext(ctx, `SELECT id,desired,created,expires,actor FROM access_history WHERE device_id=? ORDER BY rowid DESC LIMIT 50`, id)
	if err != nil {
		deviceDBError(w)
		return
	}
	defer rows.Close()
	history := []accessPolicy{}
	for rows.Next() {
		var entry accessPolicy
		var created int64
		var expires sql.NullInt64
		if err := rows.Scan(&entry.ID, &entry.Desired, &created, &expires, &entry.Actor); err != nil {
			deviceDBError(w)
			return
		}
		entry.Created = time.Unix(created, 0).UTC()
		entry.Applied = "not_applied"
		if expires.Valid {
			end := time.Unix(expires.Int64, 0).UTC()
			entry.Expires = &end
		}
		history = append(history, entry)
	}
	if rows.Err() != nil {
		deviceDBError(w)
		return
	}
	effective := "default"
	if len(history) > 0 && (history[0].Expires == nil || history[0].Expires.After(now)) {
		effective = history[0].Desired
	}
	respond(w, 200, map[string]any{"mode": "dry_run", "desired": effective, "applied": "not_applied", "preview": preview, "history": history, "execution": simulateExecution(history, preview, now)})
}
