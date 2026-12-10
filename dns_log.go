package main

import (
	"net/http"
	"strconv"
	"strings"
)

// dnsLog is a read-only, bounded view of retained real DNS events.
// The cache snapshot is deliberately not used as evidence of a DNS decision.
func (a *application) dnsLog(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	decision := q.Get("decision")
	search := strings.ToLower(strings.TrimSpace(q.Get("q")))
	before := int64(0)
	if raw := q.Get("before"); raw != "" {
		v, e := strconv.ParseInt(raw, 10, 64)
		if e != nil || v <= 0 {
			respond(w, 400, map[string]string{"error": "Cursor inválido."})
			return
		}
		before = v
	}
	if len(search) > 253 {
		respond(w, 400, map[string]string{"error": "Pesquisa muito longa."})
		return
	}
	where := " WHERE 1=1"
	args := []any{}
	switch decision {
	case "", "all":
	case "allow":
		where += " AND decision IN ('allow','would_block')"
	case "block", "would_block", "error":
		where += " AND decision=?"
		args = append(args, decision)
	default:
		respond(w, 400, map[string]string{"error": "Filtro inválido."})
		return
	}
	if search != "" {
		where += " AND (instr(domain,?)>0 OR instr(client,?)>0)"
		args = append(args, search, search)
	}
	if before > 0 {
		where += " AND id<?"
		args = append(args, before)
	}
	rows, e := a.db.QueryContext(r.Context(), "SELECT id,at,client,domain,app,category,qtype,decision,policy,rcode,latency,cached FROM dns_query_events"+where+" ORDER BY id DESC LIMIT 101", args...)
	if e != nil {
		dnsError(w)
		return
	}
	defer rows.Close()
	type entry struct {
		ID int64
		queryEvent
		RuleEligible bool
	}
	events := []entry{}
	var next int64
	for rows.Next() {
		var v entry
		if rows.Scan(&v.ID, &v.At, &v.Client, &v.Domain, &v.App, &v.Category, &v.Type, &v.Decision, &v.Policy, &v.Rcode, &v.Latency, &v.Cached) != nil {
			dnsError(w)
			return
		}
		if len(events) == 100 {
			next = events[99].ID
			break
		}
		_, err := normalizeDomain(v.Domain)
		v.RuleEligible = err == nil
		events = append(events, v)
	}
	if rows.Err() != nil {
		dnsError(w)
		return
	}
	respond(w, 200, map[string]any{"events": events, "next": next})
}
