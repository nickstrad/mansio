# Request path

```mermaid
graph TD
    sdk["TypeScript SDK"]
    agentd["Go agentd"]
    sqlite["Local SQLite files"]
    sdk -->|1| agentd
    agentd -->|2| sqlite
```

| # | From           | To                 | Relationship                        |
| - | -------------- | ------------------ | ----------------------------------- |
| 1 | TypeScript SDK | Go agentd          | POST /v1/ops with a signed ticket   |
| 2 | Go agentd      | Local SQLite files | Read and commit document operations |

Each tenant and app pair has one SQLite file in db_dir. A mutation succeeds after the local SQLite commit.
