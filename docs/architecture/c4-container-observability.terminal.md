# Observability path

```text
┌───────────────────┐    ┌──────────┐
│                   │    │          │
│     Go agentd     │◄3──┤ Operator │
│                   │    │          │
└─────────┬─────────┘    └─────┬────┘
          │                    │
          1                    │
          ▼                    │
┌───────────────────┐          │
│                   │          │
│ Local JSONL files │◄───2─────┘
│                   │
└───────────────────┘
```

| # | From      | To                | Relationship                      |
| - | --------- | ----------------- | --------------------------------- |
| 1 | Go agentd | Local JSONL files | Record request events             |
| 2 | Operator  | Local JSONL files | Inspect request traces            |
| 3 | Operator  | Go agentd         | Scrape /metrics and check /readyz |

The optional event logger writes bounded, rotating files. The SDK supplies a trace ID.
