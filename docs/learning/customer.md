# Learning path: customer

For someone who builds an application on the platform: you write a schema and handlers in TypeScript and call
them through the SDK. You do not need to read any Go. Work through this top to bottom. Each step is something
to run, read or try, followed by why it matters. Paths are from the repo root. Setup for every command:
`export PATH="$HOME/.deno/bin:$PATH"`.

## Phase 1: See what you get

1. Read the first screen of `README.md` (down to "Repository layout").

   It states the deal: you write schemas and document handlers, not SQL, and your handlers run in your own
   process. Everything you learn after this is detail on that.

2. Read `examples/tic-tac-toe/schema.ts`, `examples/tic-tac-toe/functions.ts` and
   `examples/tic-tac-toe/rules.ts`.

   This tic-tac-toe app is a complete example of what you will write. Notice there is no SQL, no connection
   and no transaction code anywhere in it.

3. Follow the [local guide](../guide.md) to start agentd. Leave it running for the examples below.

4. Read [the demo client](../../scripts/local-demo.ts). It signs a local ticket, creates a client, and calls a
   query or mutation.

## Phase 2: Write and call your own handlers

**Follow one move**

For a legal move on an uncached game, the handler checks the board in your process. The board update and move
record commit together. The version guard catches a competing update between reading the board and submitting
the move.

<!-- deno-fmt-ignore-start -->
<!-- draw-visual: diagrams/customer-move.mmd -->
```text
┌──────────┐     ┌────────┐
│ Your app │     │ agentd │
└─────┬────┘     └────┬───┘
      │               │
      │ Get game      │
      ├──────────────►│
      │               │
      │ Board and version
      │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤
      │               │
┌────────────┐        │
│ Check move │        │
└────────────┘        │
      │               │
      │ Guard, patch, insert move
      ├──────────────►│
      │               │
      │ Committed     │
      │◄┈┈┈┈┈┈┈┈┈┈┈┈┈┈┤
      │               │
```
<!-- deno-fmt-ignore-end -->

5. Create a game with `deno task demo create` and read it with `deno task demo get GAME_ID`.

6. Restart agentd and read the same game. Each tenant and application pair is stored in one SQLite file.

7. Read "Two physical layouts, same logical schema" in `README.md` for schema fingerprints and the two
   supported SQLite layouts.

8. Read `sdk/schema.ts` and `sdk/functions.ts` (the exports and their comments).

   These are the two builders you use every day: `defineTable` with the `v.*` field types, and
   `defineFunctions` for `query` and `mutation`. Argument and result types are inferred from them.

9. Read "Query language and semantics" in `README.md`, then the public surface of `sdk/db.ts`.

   This is the complete list of what you can ask for: `get`, `find` with equality and `gt`, `sort`, `limit`,
   `count`, `countBy`, and the three writes. It also says plainly what is not supported (joins, optional
   fields, cursors), so you can design around it.

10. Add a handler of your own to `examples/tic-tac-toe/functions.ts` (for example a `resignGame` mutation or a
    `gamesByPlayer` query) and call it from a copy of `scripts/local-demo.ts`.

    Writing one handler teaches more than reading ten. If the types guide you to the right call without the
    docs, the SDK is doing its job.

11. Add a field or an index in `examples/tic-tac-toe/schema.ts`, call the old database, and read the error.

    You get a `RemoteError` with status 409 and `remoteTag: "SchemaDriftError"`: the server knows no schema
    with your new fingerprint for this app, and there is no automatic migration. Knowing this early shapes how
    you plan schema changes. Note the pattern: server errors reach you as `RemoteError`, and you tell them
    apart by `remoteTag`.

## Phase 3: The rules your handlers must follow

12. Read "App-facing client" in `README.md`, slowly.

    This is the contract between your handler and the platform: all reads of one run hold in one snapshot,
    writes are buffered, and one atomic commit carries them. It is the most important text for an app author.

13. Read the README's "Transaction and consistency contract" section.

    It says exactly what an acknowledged write means and what isolation you get. Rely on what this section
    promises and nothing more.

14. Learn the rule "handlers may run more than once": put a `console.log` in `makeMove`, create two clients,
    have both call `getGame` on one game (this warms both caches), then run both `makeMove` calls together
    with `Promise.all`.

    You will see three handler runs for two calls: the loser ran twice, the second time on the new state.

    When another writer changes something your handler read, the SDK re-runs the handler on the new state. So
    a handler must have no side effects beyond `db`: no emails, no HTTP calls, no counters.

15. Read the `find(...).unguarded()` paragraph in `docs/notes/ir/read-path.md` ("Traps").

    A `find` in a mutation guards the whole table: any change to that table makes your commit retry. For a
    display-only read on a busy table, `unguarded()` avoids needless re-runs.

16. Run `deno test -A tests/unit/sdk_read_path_test.ts` and read the test names.

    Each test counts requests, so it shows what your code costs in round trips: batch reads with `db.getMany`
    or `Effect.all([...], { batching: true })`, and a warm mutation is one trip thanks to the client cache.

17. Note the limits: one commit holds at most 64 operations, and collection reads default to 100 results and
    cap at 1000.

    The 64 counts the asserts derived from your reads plus your writes, so a handler that reads first has
    fewer writes left. Past it the call fails locally (a `RemoteError` tagged `RuleError`) before anything is
    sent. Design large jobs as several calls.

## Phase 4: Errors, retries and credentials

18. Read `core/errors.ts` and the "Troubleshooting" section of `docs/guide.md`.

    Errors are typed and tagged, and troubleshooting maps each symptom to its cause and fix. Between them you
    can handle every failure your application will see.

19. Read `docs/retry-contract.md`.

    It is the table of what the SDK does for each answer: what it retries for you and what it gives up on. The
    key cases: `expired` is final, and no answer at all is retried but "may have applied". A `ConflictError`
    your own handler raises is not in the table: it is yours to handle (`sdk/client.ts`).

20. Stop agentd, run `deno task demo create`, and look at the error you get.

    After about two seconds of retries you get `Unavailable` with `code: "transport"` and
    `mayHaveApplied: true` (the flag is conservative: it is set whenever nothing answered). Seeing it once
    tells you what to catch in production. The SDK's own retries of one commit keep its request id, so they
    apply at most once; a new call from your code gets a new id and is a new write.

21. Read "SDK walkthrough" in `docs/guide.md`.

    The developer configures the SDK with an endpoint and a ticket for the local database. See the
    [quickstart](../guide.md) for the runnable example.
