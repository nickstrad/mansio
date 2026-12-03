# Observability path

```mermaid
graph TD
    agentd["Go agentd"]
    events["Local JSONL files"]
    operator["Operator"]
    agentd -->|1| events
    operator -->|2| events
    operator -->|3| agentd
```

| # | From      | To                | Relationship                      |
| - | --------- | ----------------- | --------------------------------- |
| 1 | Go agentd | Local JSONL files | Record request events             |
| 2 | Operator  | Local JSONL files | Inspect request traces            |
| 3 | Operator  | Go agentd         | Scrape /metrics and check /readyz |

The optional event logger writes bounded, rotating files. The SDK supplies a trace ID.
