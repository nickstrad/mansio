# Go server components

```text
┌────────────────────────────────────┐
│                                    │
│     HTTP handler and admission     │
│                                    │
└──────────────────┬─────────────────┘
                   │
                   1
                   ▼
┌────────────────────────────────────┐
│                                    │
│           Database actor           │
│                                    │
└──────────────────┬─────────────────┘
                   │
                   2
                   ▼
┌────────────────────────────────────┐
│                                    │
│ Document executor and SQL compiler │
│                                    │
└──────────────────┬─────────────────┘
                   │
                   3
                   ▼
┌────────────────────────────────────┐
│                                    │
│     SQLite connection and file     │
│                                    │
└────────────────────────────────────┘
```

| # | From                               | To                                 | Relationship                          |
| - | ---------------------------------- | ---------------------------------- | ------------------------------------- |
| 1 | HTTP handler and admission         | Database actor                     | Decode IR, verify ticket, and enqueue |
| 2 | Database actor                     | Document executor and SQL compiler | Run an IR transaction                 |
| 3 | Document executor and SQL compiler | SQLite connection and file         | Execute parameterized SQL             |

A goroutine owns the writer for each database. An optional pool runs reads on separate connections.
