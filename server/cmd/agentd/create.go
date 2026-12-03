package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/nickstrad/mansio/server/internal/actor"
	"github.com/nickstrad/mansio/server/internal/front"
)

// creatingHost is static mode with create_dbs: a database not served yet is created (an empty file in db_dir)
// and opened on its first admitted request; the first request then creates its tables (front initDB).
// Creations are serialized (one at a time per agent: they are rare and fast), never under the host's lock.
//
// Creation is capped, so nothing accumulates without bound: at most max_dbs databases on the agent and max_dbs_per_tenant per
// tenant (the part of the id before ':'), counting those found at start. Past a cap the request fails
// QuotaExceeded (429) and nothing is created.
type creatingHost struct {
	*front.StaticHost
	cfg       *Config
	mu        sync.Mutex
	next      int            // the next actor id
	total     int            // databases served (found at start + created)
	perTenant map[string]int // the same, by tenant
}

func newCreatingHost(host *front.StaticHost, cfg *Config, dbs []string) *creatingHost {
	h := &creatingHost{StaticHost: host, cfg: cfg, next: len(dbs), total: len(dbs), perTenant: map[string]int{}}
	for _, db := range dbs {
		h.perTenant[tenantOf(db)]++
	}
	return h
}

// tenantOf is a database id's tenant: the part before ':' (ADR 0011), or the whole id.
func tenantOf(db string) string {
	t, _, _ := strings.Cut(db, ":")
	return t
}

func (h *creatingHost) Lookup(ctx context.Context, db string) (*actor.Actor, error) {
	a, err := h.StaticHost.Lookup(ctx, db)
	if !errors.Is(err, front.ErrUnknownDB) {
		return a, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if a, err := h.StaticHost.Lookup(ctx, db); !errors.Is(err, front.ErrUnknownDB) {
		return a, err // created meanwhile
	}
	tenant := tenantOf(db)
	switch {
	case h.total >= h.cfg.MaxDBs:
		return nil, &front.QuotaError{Scope: "agent", Limit: h.cfg.MaxDBs}
	case h.perTenant[tenant] >= h.cfg.MaxDBsPerTenant:
		return nil, &front.QuotaError{Scope: "tenant", Limit: h.cfg.MaxDBsPerTenant}
	}
	path := dbPath(h.cfg, db)
	created := false // whether this call made the file (a leftover one is kept as found)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	switch {
	case err == nil:
		created = true
		f.Close()
	case !errors.Is(err, os.ErrExist):
		return nil, fmt.Errorf("%w: cannot create database %s: %w", front.ErrUnavailable, db, err)
	}
	a = actor.New(h.next+1, path, h.cfg.actorConfig())
	if err := a.Start(true); err != nil {
		a.Close()
		if created {
			os.Remove(path) // the empty file this call made; nothing else refers to it
		}
		return nil, fmt.Errorf("%w: cannot open new database %s: %w", front.ErrUnavailable, db, err)
	}
	h.next++
	if !h.StaticHost.Add(db, a) {
		a.Close()
		return nil, fmt.Errorf("%w: host closed", front.ErrShed)
	}
	h.total++
	h.perTenant[tenant]++
	return a, nil
}

// creatingAdmitter admits a database not in the static table at default_epoch (create_dbs).
type creatingAdmitter struct {
	front.Admitter                      // the static table, behind startup
	table          front.StaticAdmitter // the databases found at start (at their configured epochs)
	epoch          uint64
}

func (a creatingAdmitter) Admit(db string, epoch uint64) (func(), error) {
	if _, known := a.table[db]; !known && epoch == a.epoch {
		return func() {}, nil
	}
	return a.Admitter.Admit(db, epoch)
}
