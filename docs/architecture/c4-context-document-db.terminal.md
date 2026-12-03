# System context

```text
┌────────────────────┐    ┌──────────┐
│                    │    │          │
│ Application caller │    │ Operator │
│                    │    │          │
└──────────┬─────────┘    └─────┬────┘
           │                    │
           1                    │
           ▼                    │
┌────────────────────┐          │
│                    │          │
│       Mansio       │◄───2─────┘
│                    │
└────────────────────┘
```

| # | From               | To     | Relationship                 |
| - | ------------------ | ------ | ---------------------------- |
| 1 | Application caller | Mansio | Read and change documents    |
| 2 | Operator           | Mansio | Configure and observe agentd |

Application handlers run in the TypeScript SDK. An operator supplies the schemas and ticket public keys.
