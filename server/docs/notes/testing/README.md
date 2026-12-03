# Go verification

Run `go test ./...` from `server/`. From the root, `deno task go:ci` checks formatting, runs vet and race
tests, and reruns with assertions disabled. The Go tests use temporary SQLite files and test tickets.
The [repository testing guide](../../../../docs/testing.md) covers the SDK and end-to-end checks.
