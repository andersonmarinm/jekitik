package main

import (
	"context"
	"database/sql"
	"net/http"
	"sort"
	"time"
)

type dnsMetric struct {
	Name                                        string
	Total, Allowed, Blocked, WouldBlock, Failed int64
}

func dnsMetricRows(ctx context.Context, tx *sql.Tx, field string, start int64) ([]dnsMetric, error) {
	// Column identifiers are internal constants, never request parameters.
	if field != "app" && field != "category" && field != "client" {
		return nil, sql.ErrNoRows
	}
	rows, e := tx.QueryContext(ctx, "SELECT "+field+",count(*),sum(decision IN ('allow','would_block')),sum(decision='block'),sum(decision='would_block'),sum(decision='error') FROM dns_query_events WHERE at>=? GROUP BY "+field+" ORDER BY count(*) DESC,"+field, start)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []dnsMetric{}
	for rows.Next() {
		var m dnsMetric
		if e = rows.Scan(&m.Name, &m.Total, &m.Allowed, &m.Blocked, &m.WouldBlock, &m.Failed); e != nil {
			return nil, e
		}
		if m.Name == "" {
			m.Name = "Não identificado"
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func dnsDashboardMetrics(ctx context.Context, db *sql.DB, start int64) (map[string]any, error) {
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	var total, allowed, blocked, wouldBlock, failed, domains, clients, cached, first, last, retainedFirst, retainedLast, through int64
	var latency float64
	e = tx.QueryRowContext(ctx, "SELECT count(*),COALESCE(sum(decision IN ('allow','would_block')),0),COALESCE(sum(decision='block'),0),COALESCE(sum(decision='would_block'),0),COALESCE(sum(decision='error'),0),count(DISTINCT domain),count(DISTINCT client),COALESCE(sum(cached),0),COALESCE(avg(latency),0),COALESCE(min(at),0),COALESCE(max(at),0),COALESCE(max(id),0) FROM dns_query_events WHERE at>=?", start).Scan(&total, &allowed, &blocked, &wouldBlock, &failed, &domains, &clients, &cached, &latency, &first, &last, &through)
	if e != nil {
		return nil, e
	}
	if e = tx.QueryRowContext(ctx, "SELECT COALESCE(min(at),0),COALESCE(max(at),0) FROM dns_query_events").Scan(&retainedFirst, &retainedLast); e != nil {
		return nil, e
	}
	apps, e := dnsMetricRows(ctx, tx, "app", start)
	if e != nil {
		return nil, e
	}
	cats, e := dnsMetricRows(ctx, tx, "category", start)
	if e != nil {
		return nil, e
	}
	origins, e := dnsMetricRows(ctx, tx, "client", start)
	if e != nil {
		return nil, e
	}
	// Keep response bounded. App/category values originate from bounded local catalog.
	sort.SliceStable(origins, func(i, j int) bool { return origins[i].Total > origins[j].Total })
	if len(origins) > 20 {
		origins = origins[:20]
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return map[string]any{"through": through, "total": total, "allowed": allowed, "blocked": blocked, "wouldBlock": wouldBlock, "failed": failed, "domains": domains, "clients": clients, "cached": cached, "latency": latency, "first": first, "last": last, "retainedFirst": retainedFirst, "retainedLast": retainedLast, "apps": apps, "categories": cats, "origins": origins}, nil
}
func (a *application) dnsDashboard(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("period")
	if p == "" {
		p = "today"
	}
	start, e := periodStart(p, time.Now())
	if e != nil {
		respond(w, 400, map[string]string{"error": "Período inválido."})
		return
	}
	v, e := dnsDashboardMetrics(r.Context(), a.db, start)
	if e != nil {
		dnsError(w)
		return
	}
	mode := "disabled"
	state := "disabled"
	if a.resolver != nil {
		s := a.resolver
		s.mu.Lock()
		status, e := s.statusLocked()
		s.mu.Unlock()
		if e != nil {
			dnsError(w)
			return
		}
		mode, _ = status["effectiveMode"].(string)
		state, _ = status["state"].(string)
		v["dropped"] = s.dropped.Load()
	}
	v["mode"] = mode
	v["state"] = state
	v["from"] = start
	v["at"] = time.Now().Unix()
	v["period"] = p
	respond(w, 200, v)
}
