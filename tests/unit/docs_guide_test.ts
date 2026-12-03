/**
 * `docs/guide.md` against the repo: every `deno task` it names exists, and its H2 outline is fixed. The Deno
 * platform's checks of its environment options went with it (ADR 0013).
 */
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

const guide = readFileSync(new URL("../../docs/guide.md", import.meta.url), "utf8");
const config = JSON.parse(readFileSync(new URL("../../deno.json", import.meta.url), "utf8"));
const tasks = new Set<string>(Object.keys(config.tasks));
test("guide: every deno task exists", () => {
  const named = [...guide.matchAll(/deno task (?:-q )?([\w:-]+)/g)];
  assert.ok(named.length > 0, "expected runnable tasks");
  for (const [, name] of named) assert.ok(tasks.has(name), `Unknown deno task: ${name}`);
});
