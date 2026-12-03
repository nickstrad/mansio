# 0013. Go is the server runtime

The Go server replaced the former Deno backend. TypeScript still defines the SDK and the compiler oracle.
Application handlers run in the caller process. The server accepts the versioned IR at `POST /v1/ops` and runs
it through the SQLite actor. The shared IR vectors exercise both implementations.

See [ADR 0015](0015-single-node-sqlite.md) for the current single-node deployment.
