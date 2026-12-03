# Mansio server

`agentd` serves local SQLite databases over `POST /v1/ops`. The SDK runs application handlers in the caller
and sends their database operations as IR. The Go node verifies the Ed25519 ticket, admits the request to
the database actor, compiles the operations to parameterized SQL, and returns the result.

Each database is a `<tenant>:<app>.db` file in `db_dir`. The actor serializes writes on its writer
connection and can dispatch reads to a read pool. Mutations return success after SQLite commits.
When `create_dbs` is enabled, the first request can create the database from a schema in `schemas_dir`.

See the [quickstart](../docs/guide.md), [config reference](cmd/agentd/config.go), and
[request path diagrams](../docs/architecture/README.md). The benchmark commands `frontbench` and
`sqlbench` are under `cmd/bench`. Run `go test ./...` from this directory.
