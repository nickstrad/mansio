# Go server components

```mermaid
graph TD
    front["HTTP handler and admission"]
    actor["Database actor"]
    exec["Document executor and SQL compiler"]
    sqlite["SQLite connection and file"]
    front -->|1| actor
    actor -->|2| exec
    exec -->|3| sqlite
```

| # | From                               | To                                 | Relationship                          |
| - | ---------------------------------- | ---------------------------------- | ------------------------------------- |
| 1 | HTTP handler and admission         | Database actor                     | Decode IR, verify ticket, and enqueue |
| 2 | Database actor                     | Document executor and SQL compiler | Run an IR transaction                 |
| 3 | Document executor and SQL compiler | SQLite connection and file         | Execute parameterized SQL             |

A goroutine owns the writer for each database. An optional pool runs reads on separate connections.
