# Agent shutdown

The agent stops background startup and readiness workers, drains HTTP within `drain_timeout`,
and closes the local actor host within the remaining `shutdown_budget`. The actor host closes
SQLite connections and answers queued work it could not start. The event logger gets a short
separate budget to finish writing buffered records.

**Where the shutdown budget goes**

A longer HTTP drain leaves less time for the actor host. The logger gets a separate opportunity to flush buffered records.

<!-- draw-visual: diagrams/shutdown-order.mmd -->
```text
┌─────────────────────────────────┐
│      Stop readiness workers     │
└────────────────┬────────────────┘
                 ▼
┌─────────────────────────────────┐
│            Drain HTTP           │
└────────────────┬────────────────┘
                 ▼
┌─────────────────────────────────┐
│ Close actors with remaining time│
└────────────────┬────────────────┘
                 ▼
┌─────────────────────────────────┐
│Finish logging on separate budget│
└─────────────────────────────────┘
```

The [shutdown tests](../../../cmd/agentd/lifecycle_test.go) cover drain timing and SIGTERM.
