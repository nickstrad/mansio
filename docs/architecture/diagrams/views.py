"""Nodes, relationships and notes for the single-node diagrams."""

VIEWS = {
    "c4-context-document-db": (
        "System context",
        {
            "caller": "Application caller",
            "mansio": "Mansio",
            "operator": "Operator",
        },
        [
            ("caller", "mansio", "Read and change documents"),
            ("operator", "mansio", "Configure and observe agentd"),
        ],
        "Application handlers run in the TypeScript SDK. An operator supplies the schemas and ticket public keys.",
    ),
    "c4-container-platform": (
        "Request path",
        {
            "sdk": "TypeScript SDK",
            "agentd": "Go agentd",
            "sqlite": "Local SQLite files",
        },
        [
            ("sdk", "agentd", "POST /v1/ops with a signed ticket"),
            ("agentd", "sqlite", "Read and commit document operations"),
        ],
        "Each tenant and app pair has one SQLite file in db_dir. A mutation succeeds after the local SQLite commit.",
    ),
    "c4-component-server": (
        "Go server components",
        {
            "front": "HTTP handler and admission",
            "actor": "Database actor",
            "exec": "Document executor and SQL compiler",
            "sqlite": "SQLite connection and file",
        },
        [
            ("front", "actor", "Decode IR, verify ticket, and enqueue"),
            ("actor", "exec", "Run an IR transaction"),
            ("exec", "sqlite", "Execute parameterized SQL"),
        ],
        "A goroutine owns the writer for each database. An optional pool runs reads on separate connections.",
    ),
    "c4-container-observability": (
        "Observability path",
        {
            "agentd": "Go agentd",
            "events": "Local JSONL files",
            "operator": "Operator",
        },
        [
            ("agentd", "events", "Record request events"),
            ("operator", "events", "Inspect request traces"),
            ("operator", "agentd", "Scrape /metrics and check /readyz"),
        ],
        "The optional event logger writes bounded, rotating files. The SDK supplies a trace ID.",
    ),
}
