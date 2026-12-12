# Operator

Start `agentd` with a local `db_dir`, a public `keys_file`, and a schema directory if you enable `create_dbs`.
The [guide](../guide.md) shows a complete configuration. Keep `db_dir` across restarts.

Use `/readyz` for readiness and `/metrics` to inspect the actor and admission queues. See
[observability](../observability.md) for the request log and [capacity](../../server/docs/capacity.md) for
queue limits.

**Start with the question**

Check readiness before tracing one slow call. If many requests slow down together, compare admission pressure
with the queue for the affected database.

<!-- deno-fmt-ignore-start -->
<!-- draw-visual: diagrams/operator-signal.mmd -->
```text
┌──────┐    ┌──────────────────┐    ┌─────────────────┐
│agentd├───►│Ready for traffic?├───►│      readyz     │
└───┬──┘    └──────────────────┘    └─────────────────┘
    │
    │       ┌──────────────────┐    ┌─────────────────┐
    ├──────►│ Queues growing?  ├───►│     metrics     │
    │       └──────────────────┘    └─────────────────┘
    │
    │       ┌──────────────────┐    ┌─────────────────┐
    └──────►│  One slow call?  ├───►│Trace ID in JSONL│
            └──────────────────┘    └─────────────────┘
```
<!-- deno-fmt-ignore-end -->
