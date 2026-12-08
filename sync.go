package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"time"
)

type endpointMetric struct {
	Path       string
	DurationMS int64
	Result     string
}
type syncReport struct {
	Start, End                   time.Time
	DurationMS                   int64
	Found, New, Updated, Offline int
	WiFi                         wifiCounts
	Endpoints                    []endpointMetric
	State                        string
}

func (i *inventory) syncOnce(parent context.Context) {
	if !i.collecting.TryLock() {
		return
	}
	defer i.collecting.Unlock()
	m := syncReport{Start: time.Now().UTC(), State: "unconfigured"}
	ctx, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	i.mu.RLock()
	if len(i.managed) > 0 {
		rows, partial, err := i.discover(ctx, &m)
		m.Found = len(rows)
		if err == nil && !partial {
			err = i.save(ctx, rows, !partial, time.Now().UTC(), &m)
		}
		switch {
		case err != nil:
			m.State = "error"
		case partial:
			m.State = "partial"
		default:
			m.State = "connected"
		}
	}
	i.mu.RUnlock()
	m.End = time.Now().UTC()
	m.DurationMS = m.End.Sub(m.Start).Milliseconds()
	i.mu.Lock()
	i.state = m.State
	if m.State == "connected" || m.State == "partial" {
		i.lastSync = m.End
	}
	i.mu.Unlock()
	if parent.Err() != nil {
		return
	}
	raw, err := json.Marshal(m)
	if err == nil {
		_, err = i.db.ExecContext(parent, "INSERT INTO sync_runs(report) VALUES(?)", string(raw))
	}
	if err != nil {
		log.Print("Falha ao registrar métricas de sincronização")
	}
}

func (a *application) syncStatus(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.QueryContext(r.Context(), "SELECT report FROM sync_runs ORDER BY id DESC LIMIT 120")
	if err != nil {
		deviceDBError(w)
		return
	}
	defer rows.Close()
	var latest *syncReport
	var durations []int64
	var total int64
	successes := 0
	for rows.Next() {
		var raw []byte
		var m syncReport
		if rows.Scan(&raw) != nil || json.Unmarshal(raw, &m) != nil {
			deviceDBError(w)
			return
		}
		if latest == nil {
			latest = &m
		}
		if m.State == "unconfigured" {
			continue
		}
		total += m.DurationMS
		durations = append(durations, m.DurationMS)
		if m.State == "connected" {
			successes++
		}
	}
	if rows.Err() != nil {
		deviceDBError(w)
		return
	}
	res := map[string]any{"latest": latest, "samples": len(durations)}
	if latest != nil {
		res["next"] = latest.Start.Add(time.Minute)
	}
	if n := len(durations); n > 0 {
		slices.Sort(durations)
		res["mean"] = float64(total) / float64(n)
		res["median"] = (float64(durations[(n-1)/2]) + float64(durations[n/2])) / 2
		res["max"] = durations[n-1]
		res["success"] = 100 * float64(successes) / float64(n)
	}
	respond(w, 200, res)
}

func endpointResult(err error) string {
	if err == nil {
		return "ok"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	return "unavailable"
}
