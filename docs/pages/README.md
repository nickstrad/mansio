# Interactive architecture viewer

The site shows Mansio's single-node architecture. It traces the TypeScript SDK to Go agentd and the local
SQLite files. The browser views cover system context, processes, Go and SDK components, observability, and
query and mutation sequences. See the [Markdown diagrams](../architecture/README.md) and the
[dataset inventory](content/mansio-go-platform/inventory.md).

From this directory:

```sh
npm ci
npm run dev
npm run check
```

The dataset is `public/architectures/mansio-go-platform.json`. Keep the model, diagrams, explanatory
documents, source references, and inventory in sync when the request path changes. The test suite checks the
bundle, source pins, relationship numbers, and scenario steps. The browser checks use Playwright Chromium.

GitHub Actions builds and deploys the viewer to [GitHub Pages](https://nickstrad.github.io/mansio/).
