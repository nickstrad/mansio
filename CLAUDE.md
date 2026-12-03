# Mansio

Mansio is a document API backed by a single Go node and local SQLite files. The TypeScript SDK runs
application handlers and sends document operations to `agentd` over `POST /v1/ops`.

See [README.md](README.md) and [the guide](docs/guide.md) for entry points, [testing](docs/testing.md) for
verification, and [the architecture index](docs/architecture/README.md) for diagrams and regeneration.

Use the [engineering standards](docs/standards/engineering.md) for changes to Go and TypeScript. For delegated
work, follow the [agent workbench guide](docs/standards/agent-work.md). See [Testing](docs/testing.md) for
verification commands.
