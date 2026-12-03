# Single-node architecture inventory

## Elements

| ID               | Label                              |
| ---------------- | ---------------------------------- |
| `application`    | Application caller                 |
| `operator`       | Operator                           |
| `platform`       | Mansio                             |
| `caller-process` | Application process                |
| `agentd`         | Go agentd                          |
| `files`          | Local SQLite files                 |
| `jsonl`          | Local request log                  |
| `sdk`            | SDK client                         |
| `read-cache`     | Document cache                     |
| `admission`      | HTTP handler and admission         |
| `actor`          | Database actor                     |
| `ir`             | Document executor and SQL compiler |

## Relationships

| ID                 | Relationship                                  |
| ------------------ | --------------------------------------------- |
| `ctx-use`          | Read and change documents                     |
| `ctx-operate`      | Configure and observe agentd                  |
| `caller-agent`     | Send document operations with a signed ticket |
| `agent-files`      | Read and commit document operations           |
| `sdk-cache`        | Read and update versioned documents           |
| `sdk-ops`          | Send document operations with a signed ticket |
| `ops-actor`        | Submit an admitted IR request                 |
| `actor-ir`         | Run a document transaction                    |
| `ir-files`         | Execute parameterized SQL                     |
| `agent-log`        | Write request events                          |
| `operator-log`     | Inspect traces by request ID                  |
| `operator-metrics` | Scrape metrics and check readiness            |

The Markdown architecture diagrams describe the same single-node request path. The interactive views also show
the SDK cache and the query and mutation request sequences. Each source link names the code baseline used to
trace that portion of the request path.
