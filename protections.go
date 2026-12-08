package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"regexp"
)

var deviceKeyPattern = regexp.MustCompile("^[0-9a-f]{32}$")

type protection struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

func (a *application) protections(ctx context.Context) ([]protection, error) {
	rows, err := a.db.QueryContext(ctx, "SELECT kind,value FROM protections ORDER BY kind,value")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rules := []protection{}
	for rows.Next() {
		var p protection
		if err = rows.Scan(&p.Kind, &p.Value); err != nil {
			return nil, err
		}
		rules = append(rules, p)
	}
	return rules, rows.Err()
}

func (a *application) protectionSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var input struct {
			Kind, Value string
			Enabled     *bool
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.Enabled == nil {
			respond(w, 400, map[string]string{"error": "Seleção inválida."})
			return
		}
		switch input.Kind {
		case "cidr":
			prefix, err := netip.ParsePrefix(input.Value)
			if err != nil || prefix.Addr().Is4In6() {
				respond(w, 400, map[string]string{"error": "CIDR inválido."})
				return
			}
			input.Value = prefix.Masked().String()
		case "device":
			if !deviceKeyPattern.MatchString(input.Value) {
				respond(w, 400, map[string]string{"error": "ID de dispositivo inválido."})
				return
			}
			var exists int
			err := a.db.QueryRowContext(r.Context(), "SELECT 1 FROM device_identity WHERE id=?", input.Value).Scan(&exists)
			if errors.Is(err, sql.ErrNoRows) {
				respond(w, 404, map[string]string{"error": "Dispositivo desconhecido."})
				return
			}
			if err != nil {
				deviceDBError(w)
				return
			}
		default:
			respond(w, 400, map[string]string{"error": "Tipo de proteção inválido."})
			return
		}
		query := "INSERT OR IGNORE INTO protections(kind,value) VALUES(?,?)"
		if !*input.Enabled {
			query = "DELETE FROM protections WHERE kind=? AND value=?"
		}
		if _, err := a.db.ExecContext(r.Context(), query, input.Kind, input.Value); err != nil {
			deviceDBError(w)
			return
		}
	}
	items, err := a.protections(r.Context())
	if err != nil {
		deviceDBError(w)
		return
	}
	respond(w, 200, map[string]any{"items": items, "configured": a.protected})
}
