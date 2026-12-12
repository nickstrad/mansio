# The read path: one snapshot, guarded finds, conflict state, cached reads

The SDK reads at one snapshot, guards reads before committing, and uses conflict witnesses to retry. See the
[IR specification](../../../ir/spec/v1.md) for table preconditions and commit sequences.

## What a run does

1. `client.query` and `client.mutation` share one loop (`sdk/client.ts`, `call`). Each iteration is a
   `Recording` (`sdk/recording.ts`) built from `RecordingOptions`: `reads`, `ids`, `now`, `writable`, `seed`,
   `cache`.
2. A `get` of a document the run does not know: a mutation asks the client's cache first (`sdk/cache.ts`); a
   hit sets `entry.unverified`. Otherwise the read is an Effect request, batched with the others asked for
   under `batching: true` (`db.getMany` does that), and sent by `Recording.fetch`.
3. `fetch` puts the run's `preconditions()` in front of the reads. The answer's `seq` becomes
   `Recording.snapshot`: everything read so far holds at it. A failed assert dies with `Restart(error, seed)`.
4. A `find` registers its table in `Recording.tables` at the sequence it was answered at; `preconditions()`
   emits `{op: "assert", table, expect: {unchangedSince}}` after the document asserts.
5. On return the client settles the run's outcome first. No commit to send (the handler failed, wrote nothing,
   or needs more than 64 ops) and `recording.pending`: `recording.verify()` sends the asserts alone, as a
   query. With writes: one mutation, asserts first.
6. On a derived conflict (commit or read), `Recording.rebase` reads `fields.seq` and `fields.current` and
   answers a `ReadSet`; the next run starts from it and reads only what it lacks.

The SDK unit tests exercise requests, conflicts, and caching. The end-to-end suite runs against the Go node.

## Server side

**Why the same document can still be a conflict**

A guarded find depends on a table. In this example the query returns a row that stays unchanged, but another
writer updates a different row in that table. The table guard protects the result set as a whole.

<!-- deno-fmt-ignore-start -->
<!-- draw-visual: diagrams/read-conflict.mmd -->
```text
┌─────┐     ┌──────────┐
│ SDK │     │ Database │
└──┬──┘     └─────┬────┘
   │              │
   │ Find games   │
   ├─────────────►│
   │              │
   │ Rows at seq 12
   │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┤
   │              │
   │   ┌──────────────────────┐
   │   │ Another game changes │
   │   └──────────────────────┘
   │              │
   │ Assert games unchanged since 12
   ├─────────────►│
   │              │
   │ Conflict     │
   │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┤
   │              │
```
<!-- deno-fmt-ignore-end -->

- `_mansio_changes(table_name, seq)`: the row named `''` is the database's commit sequence, a row per table is
  that table's last change. `docexec.Init` creates it; `docexec.Check` reports whether it exists (one subquery
  on the schema-record read, no extra statement); the first mutation on an older file creates it
  (`server/internal/docexec/seq.go`).
- A request reads the table once (`run.sequence`), and a mutation that changed a row upserts the next sequence
  for `''` and each touched table in one statement (`run.commitSequence`).
- `witness.go` completes a `ConflictError` with `seq` and `current`, capped at 65 536 bytes.
- The answer's `seq` travels as `actor.Output.Value` (a `docexec.Answer`), not in the stored body, so a
  duplicate answer has none.

## Traps

- **Effect batches only under `batching: true`.** `Effect.all([...], { concurrency: "unbounded" })` alone
  sends one request per read. Checked: the test "reads asked for together are one round trip" failed until
  `batching: true` was added to the concurrent form.
- **Statement-counting tests.** `TestStatementFailureLeavesNoTrace` and the fuzz model
  (`internal/docexec/model_fuzz_test.go`) count the statements a request issues. The sequence read and write
  are two more, after the last operation, and belong to no operation.
- **Tests that pin response bodies.** `"seq":n` is now in every non-duplicate answer (`front/ops_test.go`,
  `cmd/agentd/ops_test.go`).
- **An inserted document is not cached.** The client does not know the `_creationTime` the server stamped, so
  the first mutation on a document the same client just inserted is still two trips. A mutation answer that
  carried the request's clock reading would remove this (not implemented).
- **The find guard is the whole table.** Any change to the table fails it. `find(...).unguarded()` is the
  opt-out for display-only reads on busy tables.
- **A conflict without `current` must evict.** `rebase` drops every asserted document from the cache when the
  conflict does not say which are stale; otherwise the next run would read the same stale entries again.
- **Queries do not read the cache.** They fill it. A query has no commit to prove a cached read.
