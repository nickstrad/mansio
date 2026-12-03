# Testing

| Command               | Coverage                                                                                       |
| --------------------- | ---------------------------------------------------------------------------------------------- |
| `deno task test`      | SDK and compiler unit tests, including IR vectors                                              |
| `deno task test:prop` | Property tests and SQLite oracles                                                              |
| `deno task check`     | Type checks for the SDK, example, scripts, and tests                                           |
| `deno task go:ci`     | Go formatting, vet, race tests, and tests with assertions disabled                             |
| `deno task e2e`       | Real agentd, SDK document and aggregate queries, SQLite restart and readback, and request logs |

The end-to-end suite builds agentd with Go and starts it on loopback. It uses temporary directories and SQLite
files. Set `AGENTD_BIN` to exercise an existing binary, or `E2E_KEEP=1` to retain the test files. Use
`deno task e2e --filter documents` to run the restart test and `PROP_SEED` to replay a seed.

Use `scripts/dev/deno-linux.sh 'deno task ci'` for the full TypeScript gate. The native macOS SQLite oracle
rounds one large JSON double differently from the Linux test environment.
