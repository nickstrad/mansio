# Application developer

Run the [tic-tac-toe quickstart](../guide.md). Read [the example schema](../../examples/tic-tac-toe/schema.ts)
and [its handlers](../../examples/tic-tac-toe/functions.ts). Follow a handler call through
[client.ts](../../sdk/client.ts) and [transport.ts](../../sdk/transport.ts) to
[the Go request handler](../../server/internal/front/ops.go). The
[component diagram](../architecture/c4-component-server.github.md) shows where the actor and compiler run.

**Two trips for one mutation**

Trace a mutation that needs an uncached document. The first trip supplies the input to your handler. The
second submits the guard and the buffered change together. A cache hit can avoid the first trip.

<!-- deno-fmt-ignore-start -->
<!-- draw-visual: diagrams/developer-guard.mmd -->
```text
     ┌─────┐     ┌──────────┐
     │ SDK │     │ Go agent │
     └──┬──┘     └─────┬────┘
        │              │
        │ Get document │
        ├─────────────►│
        │              │
        │ Version 7    │
        │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┤
        │              │
┌────────────────┐     │
│ Compute change │     │
└────────────────┘     │
        │              │
        │ Assert 7 and patch
        ├─────────────►│
        │              │
        │ Success or conflict
        │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┤
        │              │
```
<!-- deno-fmt-ignore-end -->
