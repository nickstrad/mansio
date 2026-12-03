# Request IDs

A mutation supplies a request ID. The actor records the request ID and result in the same SQLite
transaction as the mutation. Reusing an applied ID before its record expires returns the original
result with `duplicate: true`. A failed mutation leaves its ID unused.

The SDK reuses the same serialized request when it retries after an ambiguous transport failure.
A new handler run after a precondition conflict generates a new ID. The protocol and retention
details are in the [IR specification](../../../../ir/spec/v1.md#7-idempotency).
