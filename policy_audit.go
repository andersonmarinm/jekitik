package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"time"

	"jekitik/internal/accesscontrol"
)

var errRequestConflict = errors.New("identificador já usado para outra política")

func (a *application) recordPolicy(ctx context.Context, actor, id, request, desired string, expires any, now time.Time, preview accessPreview) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The first write takes SQLite's writer lock before reading the previous state.
	inserted, err := tx.ExecContext(ctx, `INSERT INTO access_history(id,device_id,desired,created,expires,actor) VALUES(?,?,?,?,?,?) ON CONFLICT(device_id,id) DO NOTHING`, request, id, desired, now.Unix(), expires, actor)
	if err != nil {
		return err
	}
	n, err := inserted.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var d, user string
		if err = tx.QueryRowContext(ctx, "SELECT desired,actor FROM access_history WHERE device_id=? AND id=?", id, request).Scan(&d, &user); err != nil {
			return err
		}
		if d != desired || user != actor {
			return errRequestConflict
		}
		return tx.Commit()
	}
	var before string
	var expiry sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT desired,expires FROM access_history WHERE device_id=? AND id<>? ORDER BY rowid DESC LIMIT 1`, id, request).Scan(&before, &expiry)
	if errors.Is(err, sql.ErrNoRows) || expiry.Valid && expiry.Int64 <= now.Unix() {
		before = "default"
	} else if err != nil {
		return err
	}
	objects, err := json.Marshal(preview.Objects)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO policy_audit(device,operation,actor,created,prior,desired,applied,objects,result,attempt) VALUES(?,?,?,?,?,?,?,?,?,1)`, id, request, actor, now.Unix(), before, desired, "not_applied", string(objects), "dry_run")
	if err != nil {
		return err
	}
	days := a.auditDays
	if days <= 0 {
		days = 90
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM policy_audit WHERE created<?", now.AddDate(0, 0, -days).Unix())
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM bench_operations WHERE state IN ('verified','recovered') AND created<?", now.AddDate(0, 0, -days).Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

// BenchExecutor requires an explicit backend and fresh ownership lookup. The
// portal never constructs it. SQLite serializes competing operations per device.
type BenchExecutor struct {
	DB        *sql.DB
	Lists     accesscontrol.OwnedLists
	Identity  func(context.Context, string) ([]netip.Addr, error)
	Protected []netip.Prefix
}

func (e BenchExecutor) Execute(ctx context.Context, actor, device, op string, target []netip.Addr) error {
	if e.Identity == nil || actor == "" || device == "" || op == "" || len(e.Protected) == 0 {
		return errors.New("contexto de execução incompleto")
	}
	wanted, err := json.Marshal(target)
	if err != nil {
		return err
	}
	res, err := e.DB.ExecContext(ctx, `INSERT INTO bench_operations(device,id,actor,target,state) VALUES(?,?,?,?,'running') ON CONFLICT(device,id) DO UPDATE SET state='running',prior=NULL,applied=NULL,attempts=attempts+1,created=unixepoch()
 WHERE bench_operations.state='recovered' AND bench_operations.target=excluded.target AND bench_operations.actor=excluded.actor`, device, op, actor, string(wanted))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		var state, prior, user string
		err = e.DB.QueryRowContext(ctx, "SELECT state,target,actor FROM bench_operations WHERE device=? AND id=?", device, op).Scan(&state, &prior, &user)
		if err != nil {
			return err
		}
		if prior == string(wanted) && user == actor && state == "verified" {
			return nil
		}
		return errors.New("operação em andamento ou com recuperação pendente")
	}
	before, err := e.Lists.Addresses(ctx, device)
	if err == nil {
		b, _ := json.Marshal(before)
		_, err = e.DB.ExecContext(ctx, "UPDATE bench_operations SET prior=? WHERE device=? AND id=?", string(b), device, op)
	}
	var auditErr error
	if err == nil {
		guarded := guardedLists{OwnedLists: e.Lists, identity: e.Identity}
		err = accesscontrol.Reconcile(ctx, guarded, device, target, e.Protected, func(c accesscontrol.Change) {
			outcome := "ok"
			if c.Err != nil {
				outcome = "error"
			}
			_, writeErr := e.DB.ExecContext(context.WithoutCancel(ctx), `INSERT INTO bench_events(device,id,address,present,rollback,result) VALUES(?,?,?,?,?,?)`, device, op, c.Address.String(), c.Present, c.Rollback, outcome)
			auditErr = errors.Join(auditErr, writeErr)
		})
	}
	err = errors.Join(err, auditErr)
	state := "verified"
	if err != nil {
		state = "review"
	}
	verifyCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	observed, readErr := e.Lists.Addresses(verifyCtx, device)
	var applied any
	if readErr != nil {
		state = "review"
		err = errors.Join(err, readErr)
	} else {
		snapshot, _ := json.Marshal(observed)
		applied = string(snapshot)
	}
	_, writeErr := e.DB.ExecContext(verifyCtx, "UPDATE bench_operations SET state=?,applied=? WHERE device=? AND id=?", state, applied, device, op)
	return errors.Join(err, writeErr)
}

type guardedLists struct {
	accesscontrol.OwnedLists
	identity func(context.Context, string) ([]netip.Addr, error)
}

func (g guardedLists) Set(ctx context.Context, owner string, addr netip.Addr, present bool) error {
	if present {
		addresses, err := g.identity(ctx, owner)
		if err != nil {
			return err
		}
		if !slices.Contains(addresses, addr) {
			return errors.New("vínculo de endereço alterado")
		}
	}
	return g.OwnedLists.Set(ctx, owner, addr, present)
}

// RecoverInterrupted runs in the bench worker's exclusive startup phase, before
// accepting requests. It restores previously observed lists, never TCP sessions.
func (e BenchExecutor) RecoverInterrupted(ctx context.Context) error {
	rows, err := e.DB.QueryContext(ctx, "SELECT device,id,prior FROM bench_operations WHERE state IN ('running','review')")
	if err != nil {
		return err
	}
	type item struct {
		device, id string
		prior      sql.NullString
	}
	var pending []item
	for rows.Next() {
		var p item
		if err := rows.Scan(&p.device, &p.id, &p.prior); err != nil {
			rows.Close()
			return err
		}
		pending = append(pending, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, p := range pending {
		if p.prior.Valid {
			var previous []netip.Addr
			if err := json.Unmarshal([]byte(p.prior.String), &previous); err != nil {
				return err
			}
			var auditErr error
			safe := guardedLists{OwnedLists: e.Lists, identity: e.Identity}
			err := accesscontrol.Reconcile(ctx, safe, p.device, previous, e.Protected, func(c accesscontrol.Change) {
				result := "ok"
				if c.Err != nil {
					result = "error"
				}
				_, err := e.DB.ExecContext(ctx, "INSERT INTO bench_events(device,id,address,present,rollback,result) VALUES(?,?,?,?,1,?)", p.device, p.id, c.Address.String(), c.Present, result)
				auditErr = errors.Join(auditErr, err)
			})
			if err = errors.Join(err, auditErr); err != nil {
				return err
			}
		}
		if _, err = e.DB.ExecContext(ctx, "UPDATE bench_operations SET state='recovered' WHERE device=? AND id=?", p.device, p.id); err != nil {
			return err
		}
	}
	return nil
}
