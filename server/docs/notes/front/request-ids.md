# Request IDs

A mutation supplies a request ID. The actor records the request ID and result in the same SQLite
transaction as the mutation. Reusing an applied ID before its record expires returns the original
result with `duplicate: true`. A failed mutation leaves its ID unused.

**Lost reply after commit**

Within the retention window a retry can recover the recorded result. The row change and request ID became durable in the same transaction.

<!-- draw-visual: diagrams/request-id.mmd -->
```text
┌─────┐     ┌───────┐
│ SDK │     │ Actor │
└──┬──┘     └───┬───┘
   │            │
   │ Mutation X │
   ├───────────►│
   │            │
   │ ┌──────────────────────┐
   │ │ Commit change and ID │
   │ └──────────────────────┘
   │            │
   │ Reply lost │
   │×┈┈┈┈┈┈┈┈┈┈┈┤
   │            │
   │ Resend X   │
   ├───────────►│
   │            │
   │ Stored result, duplicate
   │◄┈┈┈┈┈┈┈┈┈┈┈┤
   │            │
```

The SDK reuses the same serialized request when it retries after an ambiguous transport failure.
A new handler run after a precondition conflict generates a new ID. The protocol and retention
details are in the [IR specification](../../../../ir/spec/v1.md#7-idempotency).
