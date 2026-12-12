# Go server notes

**Where can two requests run at once?**

Each database has its own writer. Two writes to the same database share that writer. A different database can make progress independently. This view omits read connections and shows only requests that pass admission.

<!-- draw-visual: diagrams/server-overview.mmd -->
```text
┌─────────┐    ┌───────┐    ┌─────────────┐
│Admission├───►│Actor A├───►│SQLite file A│
└────┬────┘    └───────┘    └─────────────┘
     │
     │         ┌───────┐    ┌─────────────┐
     └────────►│Actor B├───►│SQLite file B│
               └───────┘    └─────────────┘
```

- [HTTP front](front/README.md)
- [Queues and backpressure](backpressure/README.md)
- [Concurrency](concurrency-in-go/README.md)
- [IR execution](ir/README.md)
- [SQLite benchmarks](sqlbench/README.md)
- [Testing](testing/README.md)
