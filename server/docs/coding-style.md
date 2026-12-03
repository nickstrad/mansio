# Go server coding style

Keep the document engine separate from I/O. The Go packages under `internal/` implement protocol rules,
compilation, execution, and admission. The entry point under `cmd/agentd` owns configuration and resource
lifetimes. An actor owns the SQLite writer for one database.

Validate input at its boundary. Use assertions for programmer errors in internal contracts and invariants.
Preserve causes as errors cross packages and classify them by type or sentinel. Log failures at the layer
that handles them.

Give queues and waits bounds. Pass cancellation through blocking work. Test the domain rules with an
independent model and run integration tests against real SQLite. See the [testing guide](../../docs/testing.md).
