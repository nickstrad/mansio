package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/nickstrad/mansio/server/internal/metrics"
	"github.com/nickstrad/mansio/server/internal/slots"
)

// The loopback admin listener exposes drain and log level controls.
const adminConcurrency = 4
const adminTimeout = 10 * time.Second

type admin struct{ *agent }

// adminHandler is the admin listener's handler.
func (a *agent) adminHandler() http.Handler {
	ad := admin{a}
	pool := slots.New(adminConcurrency)
	metrics.Queues(a.reg, func() []metrics.QueueStat { return []metrics.QueueStat{pool.Stat("admin")} })
	ep := &jsonEndpoints{log: a.log, event: "ADMIN", timeout: adminTimeout, slots: pool,
		logRefusal: func(*controlError) bool { return true }}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /admin/drain", ep.handle(ad.drain))
	mux.HandleFunc("POST /admin/loglevel", ep.handle(ad.loglevel))
	return mux
}

// drain stops the front taking queries (they are shed as draining; /readyz and /healthz say draining). It is
// one way: the process keeps running until it is stopped, and its shutdown drain then finds it done.
func (ad *admin) drain(_ context.Context, r *http.Request) (any, error) {
	ad.srv.Drain()
	n := ad.srv.InFlight()
	ad.log.Warn("admin: draining", "event", "ADMIN.DRAIN", "in_flight", n, "remote", r.RemoteAddr)
	return map[string]any{"code": "ok", "in_flight": n}, nil
}

// loglevel sets the log level.
func (ad *admin) loglevel(_ context.Context, r *http.Request) (any, error) {
	name := r.URL.Query().Get("level")
	l, ok := logLevels[name]
	if !ok {
		return nil, badRequest(fmt.Sprintf("level %q: want debug, info or warn", name))
	}
	prev := strings.ToLower(ad.level.Level().String())
	ad.level.Set(l)
	ad.log.Warn("admin: log level set", "event", "ADMIN.LOGLEVEL", "level", name, "previous", prev, "remote", r.RemoteAddr)
	return map[string]any{"code": "ok", "level": name, "previous": prev}, nil
}
