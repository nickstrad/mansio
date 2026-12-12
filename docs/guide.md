# Run Mansio locally

## Installation

You need Go 1.26 and Deno 2.9. From the repository root, initialize the tic-tac-toe demo directory:

```sh
deno task demo init
```

This creates `.mansio/` with a schema, a public key file, and a private key used by the demo client to sign
tickets. Run initialization once. It refuses to overwrite an existing directory.

## Configure and start agentd

**Which files belong on each side?**

The demo client uses the private key to sign a ticket. The agent verifies that ticket with the public key. The
database directory holds the state you need after restart.

<!-- deno-fmt-ignore-start -->
<!-- draw-visual: diagrams/guide-config.mmd -->
```text
┌─────────────┐    ┌──────────┐
│ Demo client │    │Public key│
└──────┬──────┘    └─────┬────┘
       ▼                 │
┌─────────────┐          │
│Signed ticket│          │
└──────┬──────┘          │
       ▼                 │
┌─────────────┐          │
│    agentd   │◄─────────┘
└──────┬──────┘
       ▼
┌─────────────┐
│    db_dir   │
└─────────────┘
```
<!-- deno-fmt-ignore-end -->

```sh
(cd server && go run ./cmd/agentd -config ../.mansio/agentd.json)
```

`agentd` listens on `127.0.0.1:7070`. Paths in its config are relative to the config file. Set `db_dir` to the
directory that holds the SQLite files. With `create_dbs: true`, the agent can initialize a database from a
registered schema under `schemas_dir/<app>/`. Otherwise it serves files already in `db_dir`. See the
[configuration fields](../server/cmd/agentd/config.go).

## SDK walkthrough

In a second terminal from the repository root:

```sh
game_id=$(deno task -q demo create)
deno task demo get "$game_id"
```

The demo writes a game with `client.mutation("createGame", …)` and reads it with `client.query("getGame", …)`.
Both calls go directly to `agentd`. Stop and restart the server, then run the `get` command again with the
same ID. The game is stored in `.mansio/dbs/local:tic-tac-toe.db`.

For another application, pass your schema and functions to `createPromiseClient`, with the agent's base URL
and a signed ticket scoped to its database and the requested operation. See the
[example client](../scripts/local-demo.ts) and the [IR specification](../ir/spec/v1.md).

## Observability

Use `GET /readyz` to check readiness and `GET /metrics` for request and queue metrics. Set
`event_log: { "dir": "logs", "trace_sql": true }` in the agent config to trace requests into JSONL files. See
[the request log reference](observability.md).

## Troubleshooting

- **401 `ticket_invalid`** means the ticket expired or its key, database, permissions, or audience do not
  match.
- **409 `SchemaDriftError`** means the request fingerprint differs from the stored or registered schema.
- **503 `unavailable`** can occur while the agent is opening a local file. Check `/readyz` and the agent log.
