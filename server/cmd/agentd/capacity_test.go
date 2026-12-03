package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/nickstrad/mansio/server/internal/capacity"
	"github.com/nickstrad/mansio/server/internal/eventlog"
)

var updateCapacity = flag.Bool("update", false, "rewrite agentd's section of docs/capacity.md from the config defaults")

// capacityRows is agentd's part of the capacity table, outermost first, from the config defaults.
func capacityRows() []capacity.Row {
	c := defaults()
	adm, act := c.Admission.WithDefaults(), c.Actor.Actor()
	q := func(queue string) string { return fmt.Sprintf("`mansio_queue_*{queue=%q}`", queue) }
	deadline := fmt.Sprintf("the request's deadline (`default_timeout` %v, at most `max_timeout` %v)", c.DefaultTimeout, c.MaxTimeout)
	return []capacity.Row{
		{Queue: "admission", Protects: "the actors and the CPU: statements in flight per database, tenant and VM",
			Capacity: fmt.Sprintf("queued: %d per database (`admission.db_queue`), %d per tenant (`tenant_queue`), 4 × in flight for the VM (`vm_queue`)",
				adm.DBQueue, adm.TenantQueue),
			Workers: fmt.Sprintf("in flight: %d per database (`db_in_flight`), %d per tenant (`tenant_in_flight`), 4 × GOMAXPROCS × db_in_flight for the VM (`vm_in_flight`)",
				adm.DBInFlight, adm.TenantInFlight),
			Policy:   "queues in arrival order; `shed` 503 + `Retry-After` when a queue is full or the request would finish after its deadline; `expired` 504 if it runs out while queued",
			Deadline: deadline, Metric: q("admission") + ", `mansio_admission`", Lever: capacity.NoLever + "; `POST /admin/drain` sheds new work",
			FirstLook: "`reason`: `would_expire` means statements are slow (check `mansio_request_latency_seconds`), `full` means a burst beyond the queue"},
		{Queue: "mailbox", Protects: "one database's writer (its SQLite connection)",
			Capacity: fmt.Sprintf("%d per database (`actor.mailbox_size`)", act.MailboxSize),
			Workers:  fmt.Sprintf("one goroutine per database; a batch commits up to %d writes together (`actor.max_batch`)", act.MaxBatch),
			Policy:   "`shed` 503 at once; a request found past its deadline at pickup is `expired` without running",
			Deadline: fmt.Sprintf("the request's deadline; a statement at most `statement_timeout` %v", c.StatementTimeout),
			Metric:   q("mailbox") + ", `mansio_actor_queue_depth`", Lever: capacity.NoLever,
			FirstLook: "it sits behind admission's per-database cap, so refusals here mean admission's `db_in_flight` + `db_queue` exceed the mailbox: fix the config"},
		{Queue: "read", Protects: "one database's read connections",
			Capacity: fmt.Sprintf("%d per database (`actor.mailbox_size`), only with a read pool", act.MailboxSize),
			Workers:  fmt.Sprintf("`actor.read_conns` readers per database (default %d: reads share the writer)", act.ReadConns),
			Policy:   "`shed` 503 at once, so reads never stall the writes behind them", Deadline: "as the mailbox", Metric: q("read"), Lever: capacity.NoLever,
			FirstLook: "slow reads holding every reader: `mansio_request_latency_seconds`, then `statement_timeout`"},
		{Queue: "admin", Protects: "nothing remote: the operator's own controls on the loopback admin listener",
			Capacity: fmt.Sprintf("%d slots, no queue (fixed)", adminConcurrency), Workers: "the slots", Policy: "`unavailable` 503 at once",
			Deadline: adminTimeout.String(), Metric: q("admin"), Lever: capacity.NoLever,
			FirstLook: "check whether the admin listener is receiving unexpected traffic"},
		{Queue: "events", Protects: "the event log's disk writer and its volume; the request path never waits on it",
			Capacity: fmt.Sprintf("%d records (`event_log.buffer`); on disk %d GiB (`event_log.max_total_bytes`) and %d days (`event_log.max_age`)",
				eventlog.DefaultBuffer, eventlog.DefaultMaxTotalBytes>>30, int(eventlog.DefaultMaxAge.Hours()/24)),
			Workers:   "one writer goroutine",
			Policy:    "queue full: the newest record is dropped and counted, and the next write records how many; disk over its limits: the oldest files are deleted when a new one opens",
			Deadline:  "none (telemetry); at shutdown the writer gets 2 s and counts what it could not write as lost",
			Metric:    "`mansio_eventlog_queue_depth`, `mansio_eventlog_records_total{result=\"dropped|lost\"}`, `mansio_eventlog_bytes`, `mansio_eventlog_retired_total`",
			Lever:     capacity.NoLever,
			FirstLook: "a slow or full disk under `event_log.dir`; `mansio_eventlog_retired_total` rising means files are deleted at the writer's size or age limit, before a collector shipped them"},
	}
}

// The agentd section of docs/capacity.md is what the config defaults generate (run with -update after a change).
func TestCapacityTable(t *testing.T) {
	sec := capacity.Section("agentd", "the operator of the agent VM", capacityRows())
	if err := capacity.Check("../../docs/capacity.md", "agentd", sec, *updateCapacity); err != nil {
		t.Fatal(err)
	}
}

// Every mansio_* series an alert rule names is one agentd exports (a typo would make the alert silently
// dead): the families of a running agent with an event log.
func TestAlertRulesUseRealSeries(t *testing.T) {
	rules, err := os.ReadFile("../../deploy/prometheus/backpressure.rules.yml")
	if err != nil {
		t.Fatal(err)
	}
	cfg := fixture(t, []string{"db-1"}, `,"health_listen":"127.0.0.1:0","event_log":{"dir":"events"}`)
	addrFile := filepath.Join(t.TempDir(), "addr")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stderr syncBuf
	done := make(chan int)
	go func() { done <- realMain(ctx, []string{"-config", cfg, "-addr-file", addrFile}, &stderr) }()
	waitAddr(t, addrFile, done)
	life := lifecycleAddr(t, addrFile)
	waitReady(t, life)
	res, err := http.Get("http://" + life + metricsPath)
	if err != nil {
		t.Fatal(err)
	}
	static, _ := io.ReadAll(res.Body)
	res.Body.Close()
	cancel()
	<-done

	exported := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^# TYPE (\S+) `).FindAllStringSubmatch(string(static), -1) {
		exported[m[1]] = true
	}
	named := regexp.MustCompile(`mansio_[a-z0-9_]+`).FindAllString(string(rules), -1)
	if len(named) == 0 {
		t.Fatalf("only %d series names found in the rules", len(named))
	}
	for _, name := range named {
		if !exported[name] && !exported[strings.TrimSuffix(name, "_bucket")] {
			t.Errorf("the alert rules name %s, which agentd does not export", name)
		}
	}
}
