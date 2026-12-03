# Request path

```text
┌────────────────────┐
│                    │
│   TypeScript SDK   │
│                    │
└──────────┬─────────┘
           │
           1
           ▼
┌────────────────────┐
│                    │
│     Go agentd      │
│                    │
└──────────┬─────────┘
           │
           2
           ▼
┌────────────────────┐
│                    │
│ Local SQLite files │
│                    │
└────────────────────┘
```

| # | From           | To                 | Relationship                        |
| - | -------------- | ------------------ | ----------------------------------- |
| 1 | TypeScript SDK | Go agentd          | POST /v1/ops with a signed ticket   |
| 2 | Go agentd      | Local SQLite files | Read and commit document operations |

Each tenant and app pair has one SQLite file in db_dir. A mutation succeeds after the local SQLite commit.
