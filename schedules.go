package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
)

type scheduleRule struct {
	Profile     string
	Action      string
	Days        []int
	Start, End  string
	From, Until time.Time
}
type scheduleAssignment struct{ Profile, Device, Group string }
type scheduleGroup struct {
	Name    string
	Devices []string
}
type scheduleConfig struct {
	Revision    int
	Rules       []scheduleRule
	Assignments []scheduleAssignment
	Groups      []scheduleGroup
}

var scheduleZone = func() *time.Location {
	z, err := time.LoadLocation(config("JEKITIK_TIMEZONE", "America/Sao_Paulo"))
	if err != nil {
		panic(err)
	}
	return z
}()

func validLabel(s string) bool { return len(s) > 0 && len(s) <= 80 && strings.TrimSpace(s) == s }
func validClock(s string) bool {
	t, e := time.Parse("15:04", s)
	return e == nil && t.Format("15:04") == s
}
func (c scheduleConfig) valid(devices map[string]bool) bool {
	if len(c.Rules) > 128 || len(c.Assignments) > 256 || len(c.Groups) > 64 {
		return false
	}
	profiles := map[string]bool{}
	groups := map[string]bool{}
	for _, g := range c.Groups {
		if !validLabel(g.Name) || groups[g.Name] || len(g.Devices) == 0 || len(g.Devices) > 256 {
			return false
		}
		groups[g.Name] = true
		for _, d := range g.Devices {
			if !devices[d] {
				return false
			}
		}
	}
	for _, r := range c.Rules {
		if !validLabel(r.Profile) || (r.Action != "allow" && r.Action != "block") {
			return false
		}
		profiles[r.Profile] = true
		if !r.From.IsZero() || !r.Until.IsZero() {
			if r.From.IsZero() || !r.Until.After(r.From) || len(r.Days) != 0 || r.Start != "" || r.End != "" {
				return false
			}
			continue
		}
		if len(r.Days) == 0 || len(r.Days) > 7 || !validClock(r.Start) || !validClock(r.End) || r.Start == r.End {
			return false
		}
		for _, d := range r.Days {
			if d < 0 || d > 6 {
				return false
			}
		}
	}
	for _, a := range c.Assignments {
		if !profiles[a.Profile] || (a.Group == "") == (a.Device == "") || a.Device != "" && !devices[a.Device] || a.Group != "" && !groups[a.Group] {
			return false
		}
	}
	return true
}
func (r scheduleRule) active(t time.Time) bool {
	if !r.From.IsZero() {
		return !t.Before(r.From) && t.Before(r.Until)
	}
	local := t.In(scheduleZone)
	day := int(local.Weekday())
	clock := local.Format("15:04")
	if r.End < r.Start && clock < r.End {
		return slices.Contains(r.Days, (day+6)%7)
	}
	return slices.Contains(r.Days, day) && clock >= r.Start && (r.End < r.Start || clock < r.End)
}
func (c scheduleConfig) rulesFor(id string) []scheduleRule {
	groups := map[string]bool{}
	for _, g := range c.Groups {
		if slices.Contains(g.Devices, id) {
			groups[g.Name] = true
		}
	}
	profiles := map[string]bool{}
	for _, a := range c.Assignments {
		if id != "" && (a.Device == id || groups[a.Group]) {
			profiles[a.Profile] = true
		}
	}
	var rules []scheduleRule
	for _, r := range c.Rules {
		if profiles[r.Profile] {
			rules = append(rules, r)
		}
	}
	return rules
}
func effective(rules []scheduleRule, t time.Time) string {
	action := "default"
	priority := 0
	for _, r := range rules {
		if !r.active(t) {
			continue
		}
		p := 1
		if !r.From.IsZero() {
			p += 2
		}
		if r.Action == "block" {
			p++
		}
		if p > priority {
			priority = p
			action = r.Action
		}
	}
	return action
}

type scheduleChange struct {
	At     time.Time
	Action string
}

func preview(rules []scheduleRule, now time.Time) []scheduleChange {
	now = now.In(scheduleZone)
	end := now.AddDate(0, 0, 7)
	points := []time.Time{}
	for _, r := range rules {
		if !r.From.IsZero() {
			points = append(points, r.From, r.Until)
			continue
		}
		for i := -1; i <= 7; i++ {
			d := now.AddDate(0, 0, i)
			if !slices.Contains(r.Days, int(d.Weekday())) {
				continue
			}
			for j, clock := range []string{r.Start, r.End} {
				v, _ := time.Parse("15:04", clock)
				day := d
				if j == 1 && r.End < r.Start {
					day = d.AddDate(0, 0, 1)
				}
				points = append(points, time.Date(day.Year(), day.Month(), day.Day(), v.Hour(), v.Minute(), 0, 0, scheduleZone))
			}
		}
	}
	slices.SortFunc(points, func(a, b time.Time) int { return a.Compare(b) })
	value := effective(rules, now)
	changes := []scheduleChange{{now, value}}
	for _, p := range points {
		if !p.After(now) || !p.Before(end) {
			continue
		}
		next := effective(rules, p)
		if next != value {
			changes = append(changes, scheduleChange{p, next})
			value = next
		}
	}
	return changes
}
func (a *application) schedules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if r.Method == "POST" {
		var c scheduleConfig
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&c) != nil || dec.Decode(new(any)) != io.EOF {
			respond(w, 400, map[string]string{"error": "Agenda inválida."})
			return
		}
		rows, e := a.db.QueryContext(ctx, "SELECT id FROM device_identity")
		if e != nil {
			deviceDBError(w)
			return
		}
		ids := map[string]bool{}
		for rows.Next() {
			var id string
			if rows.Scan(&id) != nil {
				rows.Close()
				deviceDBError(w)
				return
			}
			ids[id] = true
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			deviceDBError(w)
			return
		}
		if !c.valid(ids) {
			respond(w, 400, map[string]string{"error": "Confira os horários, perfis, grupos e dispositivos."})
			return
		}
		raw, _ := json.Marshal(c)
		res, e := a.db.ExecContext(ctx, `INSERT INTO schedule_revisions(revision,document) SELECT ?,? WHERE ?=(SELECT coalesce(max(revision),0) FROM schedule_revisions)`, c.Revision+1, raw, c.Revision)
		if e != nil {
			deviceDBError(w)
			return
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			respond(w, 409, map[string]string{"error": "Agenda alterada em outra sessão. Recarregue a página."})
			return
		}
	}
	var c scheduleConfig
	var raw []byte
	var rev int
	e := a.db.QueryRowContext(ctx, "SELECT revision,document FROM schedule_revisions ORDER BY revision DESC LIMIT 1").Scan(&rev, &raw)
	if e != nil && !errors.Is(e, sql.ErrNoRows) || e == nil && json.Unmarshal(raw, &c) != nil {
		deviceDBError(w)
		return
	}
	c.Revision = rev
	rows, e := a.db.QueryContext(ctx, "SELECT revision,created FROM schedule_revisions ORDER BY revision DESC LIMIT 20")
	if e != nil {
		deviceDBError(w)
		return
	}
	defer rows.Close()
	history := [][2]int64{}
	for rows.Next() {
		var h [2]int64
		if rows.Scan(&h[0], &h[1]) != nil {
			deviceDBError(w)
			return
		}
		history = append(history, h)
	}
	if rows.Err() != nil {
		deviceDBError(w)
		return
	}
	respond(w, 200, map[string]any{"config": c, "history": history, "preview": preview(c.rulesFor(r.URL.Query().Get("device")), time.Now()), "mode": "simulation", "zone": scheduleZone.String()})
}
