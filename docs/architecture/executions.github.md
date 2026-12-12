# Mansio execution paths

Follow one operation from a caller to SQLite, then explore the points where concurrency, retries and overload
change the outcome. Each heading links to the corresponding explanation and text diagram.

## [Where does the application code run?](../../README.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../diagrams/request-path.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[Handler in SDK] --> B[IR over HTTP] --> C[Go agentd] --> D[SQLite]
```
<!-- deno-fmt-ignore-end -->

## [Which files belong on each side?](../../docs/guide.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/diagrams/guide-config.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph TD
  A[Demo client] --> B[Signed ticket] --> C[agentd]
  D[Public key] --> C
  C --> E[db_dir]
```
<!-- deno-fmt-ignore-end -->

## [Follow one move](../../docs/learning/customer.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/learning/diagrams/customer-move.mmd -->
```mermaid
%% draw-visual:
sequenceDiagram
  participant A as Your app
  participant B as agentd
  A->>B: Get game
  B-->>A: Board and version
  Note over A: Check move
  A->>B: Guard, patch, insert move
  B-->>A: Committed
```
<!-- deno-fmt-ignore-end -->

## [Two trips for one mutation](../../docs/learning/developer.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/learning/diagrams/developer-guard.mmd -->
```mermaid
%% draw-visual:
sequenceDiagram
  participant S as SDK
  participant G as Go agent
  S->>G: Get document
  G-->>S: Version 7
  Note over S: Compute change
  S->>G: Assert 7 and patch
  G-->>S: Success or conflict
```
<!-- deno-fmt-ignore-end -->

## [Start with the question](../../docs/learning/operator.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/learning/diagrams/operator-signal.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[agentd] --> B[Ready for traffic?] --> C[readyz]
  A --> D[Queues growing?] --> E[metrics]
  A --> F[One slow call?] --> G[Trace ID in JSONL]
```
<!-- deno-fmt-ignore-end -->

## [Two different retry decisions](../../docs/learning/typescript-tour.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/learning/diagrams/tour-retry.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[Transport retry] --> B[Same body] --> C[Reuse ID]
  D[Guard conflict] --> E[Rerun handler] --> F[New ID]
```
<!-- deno-fmt-ignore-end -->

## [Where does the filter value go?](../../docs/notes/compiler/compile-select.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/notes/compiler/diagrams/compiler-bind.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[Equality] --> B[Null] --> C[IS NULL]
  A --> D[Non-null] --> E[Placeholder and value]
```
<!-- deno-fmt-ignore-end -->

## [Why a find asks for more rows](../../docs/notes/ir/sdk-handlers.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/notes/ir/diagrams/sdk-overlay.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph TD
  A[Server order A B C] --> B[Read three for a limit of two]
  B --> C[Apply local delete of A]
  C --> D[Return B and C]
```
<!-- deno-fmt-ignore-end -->

## [Why the same document can still be a conflict](../../docs/notes/ir/read-path.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/notes/ir/diagrams/read-conflict.mmd -->
```mermaid
%% draw-visual:
sequenceDiagram
  participant S as SDK
  participant D as Database
  S->>D: Find games
  D-->>S: Rows at seq 12
  Note over D: Another game changes
  S->>D: Assert games unchanged since 12
  D-->>S: Conflict
```
<!-- deno-fmt-ignore-end -->

## [What happens when the writer falls behind?](../../docs/notes/ir/event-log.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/notes/ir/diagrams/event-pressure.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[Emit] --> B[Room] --> C[Queue for writer]
  A --> D[Full] --> E[Count dropped event]
```
<!-- deno-fmt-ignore-end -->

## [Pick the right signal](../../docs/observability.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../docs/diagrams/observe-route.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[agentd] --> B[Event queue] --> C[JSONL files]
  A --> D[Metrics] --> E[Scraper]
  A --> F[Health] --> G[Probes]
```
<!-- deno-fmt-ignore-end -->

## [Lost reply after commit](../../server/docs/notes/front/request-ids.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/front/diagrams/request-id.mmd -->
```mermaid
%% draw-visual:
sequenceDiagram
  participant S as SDK
  participant A as Actor
  S->>A: Mutation X
  Note over A: Commit change and ID
  A--xS: Reply lost
  S->>A: Resend X
  A-->>S: Stored result, duplicate
```
<!-- deno-fmt-ignore-end -->

## [When the estimate can save a queue slot](../../server/docs/notes/backpressure/admission-sheds-what-would-expire.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/backpressure/diagrams/admission-time.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[Estimate finish] --> B[Too late] --> C[Shed with 503]
  A --> D[Time left] --> E[Allow queueing]
```
<!-- deno-fmt-ignore-end -->

## [Where the shutdown budget goes](../../server/docs/notes/backpressure/shutdown.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/backpressure/diagrams/shutdown-order.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph TD
  A[Stop readiness workers] --> B[Drain HTTP]
  B --> C[Close actors with remaining time]
  C --> D[Finish logging on separate budget]
```
<!-- deno-fmt-ignore-end -->

## [Follow one accepted mutation](../../server/docs/notes/ir/docexec-and-ops-route.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/ir/diagrams/executor-path.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph TD
  A[HandleOps] --> B[docactor.Call]
  B --> C[Database actor]
  C --> D[docexec.Run in transaction]
  D --> E[SQLite commit]
```
<!-- deno-fmt-ignore-end -->

## [The missing interleaving](../../server/docs/notes/testing/cancel-backoff-race.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/testing/diagrams/cancel-race.mmd -->
```mermaid
%% draw-visual:
sequenceDiagram
  participant W as Worker
  participant C as Cancel
  Note over W: Sees stopping false
  Note over C: Set stopping true
  Note over C: Sweep empty map
  Note over W: Register timer too late
```
<!-- deno-fmt-ignore-end -->

## [Where can two requests run at once?](../../server/docs/notes/README.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/diagrams/server-overview.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph LR
  A[Admission] --> B[Actor A] --> C[SQLite file A]
  A --> D[Actor B] --> E[SQLite file B]
```
<!-- deno-fmt-ignore-end -->

## [Why a quiet queue can still have work](../../server/docs/notes/concurrency-in-go/sqlbench-run-loop.md)

<!-- deno-fmt-ignore-start -->
<!-- draw-mermaid: ../../server/docs/notes/concurrency-in-go/diagrams/drain-counter.mmd -->
```mermaid
%% draw-visual: -x 4 -y 1 -p 0
graph TD
  A[Queued job] --> B[Worker attempt] --> C[Retry timer]
  C --> D[Requeue job]
```
<!-- deno-fmt-ignore-end -->
