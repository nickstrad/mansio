# HTTP wire contract

`POST /v1/ops` is the document endpoint. See the [IR specification](../../../../ir/spec/v1.md) and
[generated retry contract](../../../../docs/retry-contract.md).

The server also supports an internal, trusted-caller SQL endpoint for the local benchmark tools.
It uses signed tickets with database, agent, and operation scope. It shares admission and executor
limits with the document endpoint. See [front request decoding](../../../internal/front/request.go).
