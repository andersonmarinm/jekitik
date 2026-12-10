package main

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type inventorySetupStatus struct {
	Required  bool
	Monitored int
	StartedAt int64
	State     string
	Found     int
	WiFi      int
}

func initInventorySetup(db *sql.DB, i *inventory) error {
	// Existing installs with a selected scope are not forced back through onboarding.
	_, err := db.Exec("INSERT OR IGNORE INTO inventory_setup(id,completed,started_at) VALUES(1,?,0)", len(i.managed) > 0)
	return err
}
func (a *application) inventorySetupRequired() bool {
	if !a.secure || a.router == nil || a.inventory == nil {
		return false
	}
	var completed bool
	if a.db.QueryRow("SELECT completed FROM inventory_setup WHERE id=1").Scan(&completed) != nil {
		return true
	}
	return !completed
}
func (a *application) readInventorySetup(r *http.Request) (inventorySetupStatus, error) {
	s := inventorySetupStatus{Monitored: len(a.inventory.managed), State: "selection"}
	var completed bool
	if err := a.db.QueryRowContext(r.Context(), "SELECT completed,started_at FROM inventory_setup WHERE id=1").Scan(&completed, &s.StartedAt); err != nil {
		return s, err
	}
	s.Required = !completed
	if completed {
		s.State = "complete"
		return s, nil
	}
	if s.StartedAt == 0 || s.Monitored == 0 {
		return s, nil
	}
	s.State = "waiting"
	var raw []byte
	err := a.db.QueryRowContext(r.Context(), "SELECT report FROM sync_runs ORDER BY id DESC LIMIT 1").Scan(&raw)
	if err == sql.ErrNoRows {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	var m syncReport
	if err = json.Unmarshal(raw, &m); err != nil {
		return s, err
	}
	if m.Start.UnixMilli() >= s.StartedAt && m.State != "unconfigured" {
		s.State = m.State
		s.Found = m.Found
		s.WiFi = m.WiFi.Enriched
	}
	return s, nil
}
func (a *application) inventorySetupAPI(w http.ResponseWriter, r *http.Request) {
	if a.router == nil || a.inventory == nil {
		respond(w, 409, map[string]string{"error": "Conecte ao MikroTik primeiro."})
		return
	}
	i := a.inventory
	if !i.setupMu.TryLock() {
		respond(w, 409, map[string]string{"error": "Configuração em andamento. Tente novamente."})
		return
	}
	defer i.setupMu.Unlock()
	// A read lock serializes against changes to the selected scope, without
	// blocking a running collector. All database access follows inventory lock order.
	i.mu.RLock()
	defer i.mu.RUnlock()
	s, err := a.readInventorySetup(r)
	if err != nil {
		deviceDBError(w)
		return
	}
	if r.Method == "GET" {
		respond(w, 200, s)
		return
	}
	var in struct {
		Action        string
		AcceptFailure bool
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]string{"error": "Solicitação inválida."})
		return
	}
	if !s.Required {
		respond(w, 200, s)
		return
	}
	if s.Monitored == 0 {
		respond(w, 409, map[string]string{"error": "Selecione ao menos uma interface."})
		return
	}
	switch in.Action {
	case "start":
		if _, err = a.db.ExecContext(r.Context(), "UPDATE inventory_setup SET started_at=? WHERE id=1 AND completed=0", time.Now().UnixMilli()); err != nil {
			deviceDBError(w)
			return
		}
		if i.wake != nil {
			select {
			case i.wake <- struct{}{}:
			default:
			}
		}
	case "finish":
		if s.State != "connected" && !(in.AcceptFailure && (s.State == "partial" || s.State == "error")) {
			respond(w, 409, map[string]string{"error": "Aguarde o resultado da primeira coleta ou confirme a entrada com coleta incompleta."})
			return
		}
		if _, err = a.db.ExecContext(r.Context(), "UPDATE inventory_setup SET completed=1 WHERE id=1 AND completed=0"); err != nil {
			deviceDBError(w)
			return
		}
	default:
		respond(w, 400, map[string]string{"error": "Ação inválida."})
		return
	}
	s, err = a.readInventorySetup(r)
	if err != nil {
		deviceDBError(w)
		return
	}
	respond(w, 200, s)
}
