# The SDK runs handlers and talks `/v1/ops`

How the SDK (`sdk/`) turns a handler into IR requests, tells its own conflicts from the app's, retries and
routes requests, and how the e2e suite runs it against the Go server. For how reads and commits work since the
read-path changes (one snapshot, guarded finds, cached reads), see [the read path](read-path.md).

## The pieces

| File                      | Role                                                                                               |
| ------------------------- | -------------------------------------------------------------------------------------------------- |
| `sdk/client.ts`           | `createClient({functions, schema, tenant, app, endpoint and token, …})`; handler retry loop        |
| `sdk/recording.ts`        | `Recording`: a `WriteDB` that reads remotely, buffers writes, derives `assert`s                    |
| `sdk/overlay.ts`          | read-your-writes for `find` (pure)                                                                 |
| `sdk/transport.ts`        | `/v1/ops` sender with a local endpoint and signed tickets                                          |
| `sdk/retry.ts`            | policy, windowed budget, `decide` (pure)                                                           |
| `sdk/ids.ts`, `ticket.ts` | UUIDv7 ids; dev ticket minter (byte-identical to `internal/ticket` v1, Go golden in the unit test) |
| `tests/e2e/platform/*`    | `startGoAgent`, `client()` (the SDK)                                                               |

## How a mutation becomes one request

**Why a find asks for more rows**

Suppose a pending delete removes the first of three matching documents. A two-row limit would leave only one
result after applying that delete. Widening the server read by one gives the SDK the replacement row.

<!-- deno-fmt-ignore-start -->
<!-- draw-visual: diagrams/sdk-overlay.mmd -->
```text
┌─────────────────────────────┐
│      Server order A B C     │
└──────────────┬──────────────┘
               ▼
┌─────────────────────────────┐
│Read three for a limit of two│
└──────────────┬──────────────┘
               ▼
┌─────────────────────────────┐
│   Apply local delete of A   │
└──────────────┬──────────────┘
               ▼
┌─────────────────────────────┐
│        Return B and C       │
└─────────────────────────────┘
```
<!-- deno-fmt-ignore-end -->

1. `client.mutation(name, args)` looks the handler up locally (`UnknownHandlerError` 404 /
   `HandlerKindMismatch` 400) and runs `definition.invoke(recording, args)`.
2. `recording.get(t, id)`: first time, one query request `[get]`; the answer is the entry's **base** and the
   entry is **guarded**. Later gets answer from the cache, with the run's buffered writes applied (a patch
   bumps `_version` as the server will; an insert's `_creationTime` is the caller's clock — provisional).
3. `recording.find(...)` builds the same `SelectPlan` as `Documents`; with no buffered writes to that table it
   is one query `[select]`. With writes it sends **one** query (one snapshot)
   `[select with limit + displaced,
   get displaced…]`, where _displaced_ are the documents the run patched
   or deleted (an insert's fresh id has no server row, so it is not counted or fetched). A displaced document
   the run had not read takes that get as its base. `overlay` drops the touched documents' server state, adds
   their local state where it matches, and re-sorts/re-cuts (`count`/`countBy` adjusted the same way): exact,
   because at most `displaced` rows (groups) drop out. The widened limit is capped at 1000 (no cursor in v1):
   when the cap bites and the server's answer is full, the correction is accepted only if it still has `limit`
   entries none of which sorts after the server's last row; otherwise the handler fails `RuleError find-limit`
   (loud, never short). More than 63 displaced documents in one table fails `RuleError ir-op-limit`.
4. `insert` draws a UUIDv7 and answers it; `patch`/`delete` answer nothing; all are appended to the op list. A
   patch of a document the run knows is missing fails `NotFoundError` locally.
5. On return: `ops = [assert per guarded entry (version, or exists:false)] ++ writes`. Empty → no request (a
   handler that read nothing and wrote nothing). More than 64 ops fails locally (`RuleError ir-op-limit`,
   400). Otherwise one mutation with a fresh `requestId` per handler run (transport retries of that commit
   resend the same body and id).

**Derived vs app conflict.** Asserts are always the first `asserts` ops, so a `ConflictError` whose
`op <
asserts` is ours (re-run), and so is `check: "exists"` on an insert (a client-id collision: a re-run
draws new ids). Every other conflict goes to the caller. App conflicts never reach the server: `makeMove`
checks `expectedVersion` against what it read and fails locally. Re-runs: `handlerRetries` (4), pause
`random · min(250, 10·2^run)` ms, never past the call's deadline (`timeoutMs`, 10 s, covering all runs).

**Errors.** Read failures inside a handler escape as a private defect (`Escape`) so `DbError` stays the
handler's channel, and come out as the `ClientError` they were. Handler failures become `RemoteError` with
`toHttpStatus` of their tag and the error as `cause` (so e2e `remoteError(…, 409, "ConflictError")` holds).
`Unavailable` (`core/errors.ts`) is "no definite answer": `code`, `mayHaveApplied`.

## Tests

- `tests/unit/sdk_client_test.ts`: sample-app op lists, app vs derived conflicts, lost reply → duplicate,
  shed/aborted/expired, budget, ticket refresh, ticket golden, UUIDv7.
- `tests/property/sdk_test.ts`: derived asserts = the gets (versions), asserts first, reads equal a shadow
  model with the writes applied, committed state = the handler's view; concurrent increments under faults
  converge (`ok ≤ n ≤ ok + ambiguous`, exact without faults). Mutation-checked: dropping the overlay, guarding
  after a write, and changing the body between retries are each caught.
- `ir/vectors/execute.json`: 4 SDK-generated scenarios × 2 layouts (`sdk: …`, from `scripts/ir/gen-vectors.ts`
  `recordSdk`): what the SDK sends for createGame/makeMove/deleteGame and a derived-assert conflict, run by Go
  docexec (`TestExecuteVectors`).

## Traps

- **Schema layout is part of the fingerprint.** A client for `tic-tac-toe-json` must pass
  `withStorage(schema, "json")`, else every request is `SchemaDriftError`.
- **`createClient` throws** without `endpoint` or `transport` (programming error at startup).
- **The deterministic simulation does not run the TS SDK.** The cluster simulation uses a Go client with the
  SDK's rules (same request id on every attempt, reroute and retry as above); the `sdk:` vectors pin what the
  SDK sends (asserts first, same body on transport retry, new id on re-run). To drive the SDK itself
  deterministically, its seams are `transport`, `fetch`, `now`, `random`, `sleep`, `newId` and `newRequestId`.
- `find` inside a mutation was unguarded in IR v1. Since the read-path changes a `find` asserts its whole
  table unless it is `.unguarded()`, and a run reads at one snapshot ([the read path](read-path.md)).
