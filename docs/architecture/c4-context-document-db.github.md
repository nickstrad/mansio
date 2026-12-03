# System context

```mermaid
graph TD
    caller["Application caller"]
    mansio["Mansio"]
    operator["Operator"]
    caller -->|1| mansio
    operator -->|2| mansio
```

| # | From               | To     | Relationship                 |
| - | ------------------ | ------ | ---------------------------- |
| 1 | Application caller | Mansio | Read and change documents    |
| 2 | Operator           | Mansio | Configure and observe agentd |

Application handlers run in the TypeScript SDK. An operator supplies the schemas and ticket public keys.
