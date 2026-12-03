package main

import (
	"time"

	"github.com/nickstrad/mansio/server/internal/front"
	"github.com/nickstrad/mansio/server/internal/metrics"
)

// The metric catalog is documented in docs/notes/front/metrics.md; the per-queue
// families (capacity, refusals, waits) in docs/notes/backpressure/queue-metrics.md. Every
// family pulls from a component's own counters at scrape time; thresholds and alerts live in the monitoring
// config, never here. Integration points share one family per kind, labeled point="front", and the
// six outcome classes of front.OutcomeClass.

// metricsPath serves the registry on the lifecycle listener.
const metricsPath = "/metrics"

// frontMetrics exposes the request pipeline and its admission (point="front"). One snapshot per scrape: the
// admission lock is the request path's.
func frontMetrics(reg *metrics.Registry, srv *front.Server, cfg *Config) {
	var st front.ServerStats
	var adm front.AdmissionStats
	reg.OnScrape(func() { st, adm = srv.Stats(), srv.Admission().Stats() })
	// The request path's queues, outermost first. mailbox and read are per database: capacity is one actor's.
	metrics.Queues(reg, func() []metrics.QueueStat {
		adm, q, mailbox := srv.Admission().Stats(), cfg.actorQueues, cfg.actorConfig().MailboxSize
		qs := []metrics.QueueStat{
			{Queue: "admission", Capacity: adm.QueueCap, Depth: adm.Queued, Wait: srv.Admission().Wait(),
				Rejected: map[string]int64{metrics.ReasonFull: adm.Shed, "would_expire": adm.WouldExpire}},
			// Their depth is per actor too: mansio_actor_queue_depth{stat="max"} is the deepest (mailbox + read).
			{Queue: "mailbox", Capacity: mailbox, Depth: metrics.NoDepth, Rejected: map[string]int64{metrics.ReasonFull: q.MailboxFull()},
				Wait: q.MailboxWait()},
			{Queue: "read", Capacity: mailbox, Depth: metrics.NoDepth, Rejected: map[string]int64{metrics.ReasonFull: q.ReadFull()}},
		}
		return qs
	})
	reg.Add("mansio_requests_total", "Answers per integration point by outcome class and wire code.", metrics.Counter, func(e *metrics.Emit) {
		for i, c := range front.Codes {
			n := st.Outcomes[i]
			if front.OutcomeClass(c, true) == front.OutcomeClass(c, false) {
				n = [2]int64{n[0] + n[1], 0}
			} else {
				e.Value(metrics.Labels{"point", "front", "class", front.OutcomeClass(c, true), "code", string(c)}, float64(n[1]))
			}
			e.Value(metrics.Labels{"point", "front", "class", front.OutcomeClass(c, false), "code", string(c)}, float64(n[0]))
		}
	})
	reg.Add("mansio_request_latency_seconds", "Answer latency per integration point (requests that hang are counted at their deadline).",
		metrics.Histogram, func(e *metrics.Emit) {
			e.Histogram(metrics.Labels{"point", "front"}, st.LatencyBounds, st.LatencyCounts, st.LatencySum)
		})
	reg.Add("mansio_in_flight", "Requests in flight per integration point.", metrics.Gauge, func(e *metrics.Emit) {
		e.Value(metrics.Labels{"point", "front"}, float64(st.InFlight))
	})
	reg.Add("mansio_in_flight_high_water", "Most requests in flight at once since start, per integration point.", metrics.Gauge, func(e *metrics.Emit) {
		e.Value(metrics.Labels{"point", "front"}, float64(st.InFlightHighWater))
	})
	reg.Add("mansio_admission", "Admission (VM-wide): in use, queued, their high-water marks, tenants and databases with state.",
		metrics.Gauge, func(e *metrics.Emit) {
			for _, v := range []struct {
				stat string
				n    int
			}{{"in_flight", adm.InFlight}, {"queued", adm.Queued}, {"in_flight_high_water", adm.InFlightHighWater},
				{"queued_high_water", adm.QueuedHighWater}, {"tenants", adm.Tenants}, {"dbs", adm.DBs}} {
				e.Value(metrics.Labels{"stat", v.stat}, float64(v.n))
			}
		})
	reg.Add("mansio_admission_shed_total", "Requests admission refused because a queue was full (times full).", metrics.Counter, func(e *metrics.Emit) {
		e.Value(nil, float64(adm.Shed))
	})
	reg.Add("mansio_admission_drain_per_second", "Admission completions in the last whole second (the shed Retry-After's rate).",
		metrics.Gauge, func(e *metrics.Emit) { e.Value(nil, adm.DrainPerSec) })
}

// actorMetrics exposes the actors' queue depths; depths scans them once per scrape (static mode: the host's
// actors; durable mode: the open databases and the canary).
func actorMetrics(reg *metrics.Registry, depths func() []int) {
	var q front.QueueStats
	reg.OnScrape(func() { q = front.SummarizeQueues(depths()) })
	reg.Add("mansio_actor_queue_depth", "Requests queued in actors: total, deepest, and the p99 across actors.", metrics.Gauge, func(e *metrics.Emit) {
		e.Value(metrics.Labels{"stat", "total"}, float64(q.Total))
		e.Value(metrics.Labels{"stat", "max"}, float64(q.Max))
		e.Value(metrics.Labels{"stat", "p99"}, float64(q.P99))
	})
	reg.Add("mansio_actors", "Actors served (databases open, plus the canary).", metrics.Gauge, func(e *metrics.Emit) {
		e.Value(nil, float64(q.Actors))
	})
}

// lifecycleMetrics exposes startup and readiness (including the age of the oldest unfinished work). pending counts
// the databases not served yet since start: unopened (static mode) or unreconciled (durable mode).
func lifecycleMetrics(reg *metrics.Registry, pending func() int, ready *front.Readiness, started time.Time) {
	var n int
	reg.OnScrape(func() { n = pending() }) // once per scrape: durable mode's count is O(keys)
	reg.Add("mansio_startup_pending", "Databases not open or reconciled yet (refused unavailable until they are).", metrics.Gauge, func(e *metrics.Emit) {
		e.Value(nil, float64(n))
	})
	reg.Add("mansio_startup_pending_age_seconds", "How long the oldest unopened or unreconciled database has waited (0 when none).", metrics.Gauge, func(e *metrics.Emit) {
		age := 0.0
		if n > 0 {
			age = time.Since(started).Seconds()
		}
		e.Value(nil, age)
	})
	reg.Add("mansio_ready", "1 when the last readiness probe passed and is fresh.", metrics.Gauge, func(e *metrics.Emit) {
		v := 0.0
		if ready.State().Ready {
			v = 1
		}
		e.Value(nil, v)
	})
}
