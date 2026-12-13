package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"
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
	if q.Get("from") != "" || q.Get("through") != "" {
		start, err := strconv.ParseInt(q.Get("from"), 10, 64)
		through, err2 := strconv.ParseInt(q.Get("through"), 10, 64)
		if err != nil || err2 != nil || start < 0 || through < 0 || start > time.Now().Unix()+60 || q.Get("period") == "" {
			respond(w, 400, map[string]string{"error": "Filtro inválido."})
			return
		}
		if _, err = periodStart(q.Get("period"), time.Now()); err != nil {
			respond(w, 400, map[string]string{"error": "Período inválido."})
			return
		}
		where += " AND at>=? AND id<=?"
		args = append(args, start, through)
	} else if period := q.Get("period"); period != "" {
		start, err := periodStart(period, time.Now())
		if err != nil {
			respond(w, 400, map[string]string{"error": "Período inválido."})
			return
		}
		where += " AND at>=?"
		args = append(args, start)
	}
	switch q.Get("cached") {
	case "":
	case "1":
		where += " AND cached=1"
	default:
		respond(w, 400, map[string]string{"error": "Filtro inválido."})
		return
	}
	if search != "" {
		where += " AND (instr(domain,?)>0 OR instr(client,?)>0)"
		args = append(args, search, search)
	}
	group := q.Get("group")
	if group != "" {
		if group != "domain" && group != "client" {
			respond(w, 400, map[string]string{"error": "Filtro inválido."})
			return
		}
		having := ""
		if before > 0 {
			having = " HAVING max(id)<?"
			args = append(args, before)
		}
		rows, err := a.db.QueryContext(r.Context(), "SELECT "+group+",count(*),max(id) FROM dns_query_events"+where+" GROUP BY "+group+having+" ORDER BY max(id) DESC LIMIT 101", args...)
		if err != nil {
			dnsError(w)
			return
		}
		defer rows.Close()
		type item struct {
			Name  string
			Count int64
			ID    int64
		}
		items := []item{}
		var next int64
		for rows.Next() {
			var v item
			if rows.Scan(&v.Name, &v.Count, &v.ID) != nil {
				dnsError(w)
				return
			}
			if len(items) == 100 {
				next = items[99].ID
				break
			}
			items = append(items, v)
		}
		if rows.Err() != nil {
			dnsError(w)
			return
		}
		respond(w, 200, map[string]any{"events": []any{}, "groups": items, "next": next})
		return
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
