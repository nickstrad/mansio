# Architecture diagrams

| View                     | GitHub                                          | Terminal                                       |
| ------------------------ | ----------------------------------------------- | ---------------------------------------------- |
| System context           | [Mermaid](c4-context-document-db.github.md)     | [Text](c4-context-document-db.terminal.md)     |
| SDK, Go node, and SQLite | [Mermaid](c4-container-platform.github.md)      | [Text](c4-container-platform.terminal.md)      |
| Go server components     | [Mermaid](c4-component-server.github.md)        | [Text](c4-component-server.terminal.md)        |
| Request logs and metrics | [Mermaid](c4-container-observability.github.md) | [Text](c4-container-observability.terminal.md) |

For examples of how requests move through these components, see the [execution paths](executions.github.md).
The diagrams share their Mermaid sources with the text versions in the linked write-ups. Regenerate the
gallery with `draw-visual/scripts/embed.sh --update docs/architecture/executions.github.md` and refresh the
text with `draw-visual/scripts/render.py --update` on the linked files.

The four C4 views above use the same model in [views.py](diagrams/views.py). With Deno and the draw-visual
`mermaid-ascii` renderer on PATH, use `python3 docs/architecture/diagrams/render.py` to regenerate them. Add
`--check` to verify the checked-in versions. The [interactive viewer](../pages/README.md) also shows the SDK
components and the query and mutation flows.
