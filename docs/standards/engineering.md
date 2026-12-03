# Engineering standards for Mansio

These standards guide changes to the TypeScript SDK and Go node. The contract spans a client sending document
operations, a node admitting them, and SQLite completing a read or committing a mutation. A query reads the
current documents. A successful mutation acknowledges a local commit. Each new guarantee needs a test at the
boundary where callers depend on it.

## Start with a property

1. State an observable rule before changing behavior. Specify the valid inputs, failure conditions, and what
   state the caller can observe after success or failure.
2. Choose a simple independent oracle. For example, model documents with a map, generate a short sequence of
   inserts, reads, and deletes, and compare visible documents with the model after each step. For atomicity,
   inject one failure before commit and check that the previous state is still visible.
3. Generate meaningful cases, including empty inputs, limits, repeated operations and neighboring namespaces.
   Use Go fuzz targets for parsing and encoding, small state-machine generators for operation histories, and
   fast-check for SDK properties. Share wire fixtures when Go and TypeScript must agree.
4. Watch the property fail for the intended reason, implement the change, then replay the smallest failing
   case. Save a Go corpus entry, a fast-check seed and path with the generator version, or a fixed example
   that preserves the failure. Run the saved cases on ordinary test runs. Run longer randomized campaigns
   separately.

Use examples for a particular wire response or a known bug. A round trip can hide two matching mistakes.
Anchor it with an independently specified example or model. Keep clocks, ID generators, waits and transports
controllable wherever they affect a test.

## Contracts and assertions

Validate untrusted data at its first boundary. Go handlers validate wire operations before queue admission.
The SDK decodes a response as `unknown` and validates its shape before exposing a typed result. A TypeScript
type assertion alone performs no validation. Put limits on sizes and counts before allocating from them.

Write preconditions at the point that owns them, and postconditions at the state transition they constrain.
For example, an internal mutation executor accepts validated operations and may report success only after a
successful commit. A caller can violate an input constraint and receive a normal, classified error. An
impossible internal state, such as releasing an admission slot twice, calls for a programmer assertion.

Make assertions side-effect-free and cheap. Keep required validation, cleanup, synchronization and transaction
control outside assertions so builds with assertions disabled retain their behavior. Exercise both Go
assertion build modes. In TypeScript, use narrowing or an exhaustive `never` check for closed internal states
and an explicit runtime check wherever a value crosses a trust boundary.

## Dependencies, errors and logs

Keep document semantics and wire values independent of HTTP, SQLite, logging and metric exporters. Define an
interface at its consumer when it supplies a real seam. Configure concrete dependencies and shutdown in
`cmd/agentd` and at SDK construction. Prefer values with a clear owner. Copy slices, maps and mutable SDK
objects when they cross an ownership boundary and their creator could still mutate them.

- Preserve a cause as it crosses an abstraction boundary. In Go wrap with `%w` and classify with `errors.Is`
  or `errors.As`. In TypeScript use the SDK's tagged error model, preserve the underlying cause internally,
  and handle public error codes exhaustively. Keep machine decisions independent of error prose.
- At the HTTP edge map validation, saturation, cancellation and storage failures to the documented wire
  contract. Expose stable codes and actionable, sanitized details. If the client loses a mutation response,
  treat the outcome as unknown until the operation's replay contract resolves it.
- Log once at the boundary that handles the failure. Go uses structured fields through the node logger. Give
  TypeScript diagnostics an injectable receiver when callers need them. Include operation, outcome, duration
  and correlation ID where available. Keep document bodies, credentials and raw provider errors out of logs
  and responses. Keep diagnostic output separate from machine-readable results.

## Metrics independent of export

The component that observes a transition owns its measurement. Count a mutation commit after SQLite reports
success. Track requests admitted, rejected and completed at their respective transitions. Define each metric
once with its name, kind, unit, meaning, and finite label values. Keep request IDs, document IDs, and
arbitrary tenant names out of series labels.

Expose a plain snapshot containing copied values. Use a brief critical section or the state owner's loop to
take a consistent snapshot, release ownership, then perform export. An outer collector can pass that same
snapshot to a CSV writer or OpenTelemetry adapter. A TypeScript component can expose the same contract with
plain records and an injected observer. Exporter configuration, timers, SDK instruments and file handles
belong at the application edge.

Test the producer directly for counter monotonicity, gauge balance and bounded labels. Test each adapter with
a known snapshot, including units and cumulative versus delta interpretation. Collecting twice with no
intervening work must preserve cumulative values. Bound exporter buffering and time, record export failures
separately, and keep export failure independent of a database operation's result.

## Concurrency, backpressure and recovery

Give each mutable resource one identifiable owner. For a namespace actor, document who starts the goroutine,
who admits requests, who closes admission and who waits for exit. The sender responsible for a channel's
lifetime closes it after other senders have stopped. Return the value and error together. A worker must finish
even when its caller abandons the reply. A buffered one-result channel or a cancellable send can provide that
guarantee.

Pass `context.Context` through blocking Go calls and `AbortSignal` through SDK I/O and retry waits. Give waits
finite budgets, including queue wait and SQLite contention. Release acquired capacity once on every exit path.
Close result rows and complete or roll back transactions on all paths. Stop admission before shutdown, bound
any drain, and wait for owners before closing their databases. Test shutdown with work queued and in flight.
Use race-enabled Go tests and synchronization barriers for ordering-sensitive scenarios.

Apply the stability patterns from _Release It!_ when introducing a blocking dependency or increasing load:

- **Bound admission.** Specify an active-work cap, queue capacity, wait limit and observable rejection for
  each admission point. Account for aggregate capacity when multiple actors or SDK requests can run at once.
  Avoid unbounded goroutines, promise fan-out or implicit wait queues. Derive limits from measurements.
- **Isolate contention.** One stalled namespace should leave capacity for independent work. Test this with a
  deliberately blocked worker and a request to another namespace. Track queue depth, wait, rejection and
  recovery after releasing the stall.
- **Budget retries.** Give retries one owner, a finite attempt and elapsed-time budget, and cancellable
  backoff with jitter. Retry a mutation only when the protocol can recognize a replay or the caller knows it
  did not execute. Independent retries at multiple layers multiply load.
- **Exercise recovery.** Saturate the queue, cancel a waiter, inject a storage error and release the fault.
  Verify bounded outstanding work, released capacity and a successful subsequent operation. Consider a circuit
  breaker when a repeatedly failing independent dependency warrants it. Specify its trip condition, probe
  limit and recovery test with the change that introduces it.

## Where tests belong

| Scope             | What it proves in Mansio                                                                                                                                                                                                                            |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Unit and property | SDK normalization, domain rules, admission accounting, protocol decoding and model equivalence.                                                                                                                                                     |
| Integration       | Run the real executor against a temporary SQLite file. Check commit, rollback and reopening the file. Exercise the HTTP handler against its real admission path where that boundary changes.                                                        |
| System            | Start the built node with a fresh data directory and an ephemeral port. Use the public SDK to mutate and query, stop the node, start it with the same directory, and read the committed documents. Verify namespace isolation through the same API. |

Use readiness signals, deadlines and temporary resources with explicit cleanup. As the system expands, add a
journey for each new independently observable guarantee. Add overload and recovery scenarios when concurrency
or retry behavior changes. Record the exact command and result of checks that ran. The repository's
[testing guide](../testing.md) lists current entry points.

## Agent work and handoff

Use the existing `agent-work/` workbench for authorized collaboration. Record the contract, owned paths,
verification commands, results, known limits, and next executable step. Put lasting contracts in the product
docs and reproducible regressions in the regular test suite. See the [workbench workflow](agent-work.md).

## Sources

These are the sibling-repository references used for the Mansio adaptation.

- [lab-tools Go coding approach](https://github.com/nickstrad/lab-tools/blob/2d64177c35d8dcf5e6bfaffb7270253f5b48d933/GO-CODING-APPROACH.md)
  covers inward dependencies, validation, cancellation, errors, testing and handoff.
- [Object Store coding style](https://github.com/nickstrad/object-store/blob/31f9edcc18c927098eb5f21245ccdd73798dabc7/kb/docs/CODING_STYLE.md),
  [testing strategy](https://github.com/nickstrad/object-store/blob/31f9edcc18c927098eb5f21245ccdd73798dabc7/kb/docs/TESTING.md)
  and
  [observability](https://github.com/nickstrad/object-store/blob/31f9edcc18c927098eb5f21245ccdd73798dabc7/docs/observability.md)
  describe contracts, test layers, metric ownership and export boundaries.
- [mini-gateway observability](https://github.com/nickstrad/mini-gateway/blob/976ba4c4facf35a98d23f6029eeabc3d39d72c17/docs/knowledge/obs-spine.md),
  [stability research](https://github.com/nickstrad/mini-gateway/blob/976ba4c4facf35a98d23f6029eeabc3d39d72c17/docs/knowledge/release-it-pooled-connections.md)
  and
  [agent work index](https://github.com/nickstrad/mini-gateway/blob/976ba4c4facf35a98d23f6029eeabc3d39d72c17/agent_work/INDEX.md)
  show descriptor validation, adapter tests, failure-oriented testing and evidence handoff.
