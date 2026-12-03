# Agent capacity

Generated from the agentd defaults by the capacity test.

<!-- capacity:agentd:begin -->
| Queue       | Protects                                                                       | Capacity (config)                                                                                                        | Workers                                                                                                                                     | When full                                                                                                                                                          | Lives under                                                                                  | Metric                                                                                                                                          | Runtime lever                                              |
| ----------- | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- |
| `admission` | the actors and the CPU: statements in flight per database, tenant and VM       | queued: 256 per database (`admission.db_queue`), 1024 per tenant (`tenant_queue`), 4 × in flight for the VM (`vm_queue`) | in flight: 64 per database (`db_in_flight`), 256 per tenant (`tenant_in_flight`), 4 × GOMAXPROCS × db_in_flight for the VM (`vm_in_flight`) | queues in arrival order; `shed` 503 + `Retry-After` when a queue is full or the request would finish after its deadline; `expired` 504 if it runs out while queued | the request's deadline (`default_timeout` 2s, at most `max_timeout` 30s)                     | `mansio_queue_*{queue="admission"}`, `mansio_admission`                                                                                         | none (config, restart); `POST /admin/drain` sheds new work |
| `mailbox`   | one database's writer (its SQLite connection)                                  | 256 per database (`actor.mailbox_size`)                                                                                  | one goroutine per database; a batch commits up to 64 writes together (`actor.max_batch`)                                                    | `shed` 503 at once; a request found past its deadline at pickup is `expired` without running                                                                       | the request's deadline; a statement at most `statement_timeout` 1s                           | `mansio_queue_*{queue="mailbox"}`, `mansio_actor_queue_depth`                                                                                   | none (config, restart)                                     |
| `read`      | one database's read connections                                                | 256 per database (`actor.mailbox_size`), only with a read pool                                                           | `actor.read_conns` readers per database (default 0: reads share the writer)                                                                 | `shed` 503 at once, so reads never stall the writes behind them                                                                                                    | as the mailbox                                                                               | `mansio_queue_*{queue="read"}`                                                                                                                  | none (config, restart)                                     |
| `admin`     | nothing remote: the operator's own controls on the loopback admin listener     | 4 slots, no queue (fixed)                                                                                                | the slots                                                                                                                                   | `unavailable` 503 at once                                                                                                                                          | 10s                                                                                          | `mansio_queue_*{queue="admin"}`                                                                                                                 | none (config, restart)                                     |
| `events`    | the event log's disk writer and its volume; the request path never waits on it | 8192 records (`event_log.buffer`); on disk 4 GiB (`event_log.max_total_bytes`) and 45 days (`event_log.max_age`)         | one writer goroutine                                                                                                                        | queue full: the newest record is dropped and counted, and the next write records how many; disk over its limits: the oldest files are deleted when a new one opens | none (telemetry); at shutdown the writer gets 2 s and counts what it could not write as lost | `mansio_eventlog_queue_depth`, `mansio_eventlog_records_total{result="dropped|lost"}`, `mansio_eventlog_bytes`, `mansio_eventlog_retired_total` | none (config, restart)                                     |

### Runbooks: agentd

#### agentd: `admission`

- Service: agentd
- Queue name: `admission`
- Owner: the operator of the agent VM
- Policy: queues in arrival order; `shed` 503 + `Retry-After` when a queue is full or the request would finish after its deadline; `expired` 504 if it runs out while queued
- Capacity: queued: 256 per database (`admission.db_queue`), 1024 per tenant (`tenant_queue`), 4 × in flight for the VM (`vm_queue`)
- Workers: in flight: 64 per database (`db_in_flight`), 256 per tenant (`tenant_in_flight`), 4 × GOMAXPROCS × db_in_flight for the VM (`vm_in_flight`)
- Downstream dependency: the actors and the CPU: statements in flight per database, tenant and VM
- Expected full behavior: queues in arrival order; `shed` 503 + `Retry-After` when a queue is full or the request would finish after its deadline; `expired` 504 if it runs out while queued Work in it lives under: the request's deadline (`default_timeout` 2s, at most `max_timeout` 30s).
- Primary dashboard: `mansio_queue_*{queue="admission"}`, `mansio_admission`
- Rollback or feature flag: none (config, restart); `POST /admin/drain` sheds new work
- First look: `reason`: `would_expire` means statements are slow (check `mansio_request_latency_seconds`), `full` means a burst beyond the queue

#### agentd: `mailbox`

- Service: agentd
- Queue name: `mailbox`
- Owner: the operator of the agent VM
- Policy: `shed` 503 at once; a request found past its deadline at pickup is `expired` without running
- Capacity: 256 per database (`actor.mailbox_size`)
- Workers: one goroutine per database; a batch commits up to 64 writes together (`actor.max_batch`)
- Downstream dependency: one database's writer (its SQLite connection)
- Expected full behavior: `shed` 503 at once; a request found past its deadline at pickup is `expired` without running Work in it lives under: the request's deadline; a statement at most `statement_timeout` 1s.
- Primary dashboard: `mansio_queue_*{queue="mailbox"}`, `mansio_actor_queue_depth`
- Rollback or feature flag: none (config, restart)
- First look: it sits behind admission's per-database cap, so refusals here mean admission's `db_in_flight` + `db_queue` exceed the mailbox: fix the config

#### agentd: `read`

- Service: agentd
- Queue name: `read`
- Owner: the operator of the agent VM
- Policy: `shed` 503 at once, so reads never stall the writes behind them
- Capacity: 256 per database (`actor.mailbox_size`), only with a read pool
- Workers: `actor.read_conns` readers per database (default 0: reads share the writer)
- Downstream dependency: one database's read connections
- Expected full behavior: `shed` 503 at once, so reads never stall the writes behind them Work in it lives under: as the mailbox.
- Primary dashboard: `mansio_queue_*{queue="read"}`
- Rollback or feature flag: none (config, restart)
- First look: slow reads holding every reader: `mansio_request_latency_seconds`, then `statement_timeout`

#### agentd: `admin`

- Service: agentd
- Queue name: `admin`
- Owner: the operator of the agent VM
- Policy: `unavailable` 503 at once
- Capacity: 4 slots, no queue (fixed)
- Workers: the slots
- Downstream dependency: nothing remote: the operator's own controls on the loopback admin listener
- Expected full behavior: `unavailable` 503 at once Work in it lives under: 10s.
- Primary dashboard: `mansio_queue_*{queue="admin"}`
- Rollback or feature flag: none (config, restart)
- First look: check whether the admin listener is receiving unexpected traffic

#### agentd: `events`

- Service: agentd
- Queue name: `events`
- Owner: the operator of the agent VM
- Policy: queue full: the newest record is dropped and counted, and the next write records how many; disk over its limits: the oldest files are deleted when a new one opens
- Capacity: 8192 records (`event_log.buffer`); on disk 4 GiB (`event_log.max_total_bytes`) and 45 days (`event_log.max_age`)
- Workers: one writer goroutine
- Downstream dependency: the event log's disk writer and its volume; the request path never waits on it
- Expected full behavior: queue full: the newest record is dropped and counted, and the next write records how many; disk over its limits: the oldest files are deleted when a new one opens Work in it lives under: none (telemetry); at shutdown the writer gets 2 s and counts what it could not write as lost.
- Primary dashboard: `mansio_eventlog_queue_depth`, `mansio_eventlog_records_total{result="dropped|lost"}`, `mansio_eventlog_bytes`, `mansio_eventlog_retired_total`
- Rollback or feature flag: none (config, restart)
- First look: a slow or full disk under `event_log.dir`; `mansio_eventlog_retired_total` rising means files are deleted at the writer's size or age limit, before a collector shipped them
<!-- capacity:agentd:end -->
