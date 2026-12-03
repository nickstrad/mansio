/** Owned process groups, bounded commands and clean environments shared by all scenarios. */
import assert from "node:assert/strict";
import { resolve } from "node:path";
import { Effect, Either, Exit, type Scope } from "effect";
import { createClient } from "../../../sdk/client.ts";
import { functions } from "../../../examples/tic-tac-toe/functions.ts";
import { schema } from "../../../examples/tic-tac-toe/schema.ts";
import { withStorage } from "../../../sdk/schema.ts";
import { generateIssuer, mintTicket, PERM_READ, PERM_WRITE } from "../../../sdk/ticket.ts";
import type { ClientError } from "../../../core/errors.ts";
import { players, titled } from "./seed.ts";
export { assert, Effect, players };
export const apps = ["tic-tac-toe", "tic-tac-toe-json"] as const;
/** The storage layout each app's database is created with (its schema under `schemas_dir`). */
export const layoutOf = (app: string) => app === "tic-tac-toe-json" ? "json" as const : "columns" as const;
/** The tenant SDK clients name: agentd serves `local:<app>` (with tenancy, credentials decide). */
export const TENANT = "local";
export const keep = Deno.env.get("E2E_KEEP") === "1";
export const root = () => {
  const value = Deno.env.get("E2E_ROOT");
  assert.ok(value, "Run via deno task e2e; E2E_ROOT is required");
  return value;
};
export const cleanEnv = (): Record<string, string> => {
  const env: Record<string, string> = {};
  for (const key of ["PATH", "HOME", "DENO_DIR"]) {
    const value = Deno.env.get(key);
    if (value !== undefined) env[key] = value;
  }
  assert.ok(env.HOME, "HOME must be set");
  return env;
};
export const delay = (ms: number) => new Promise<void>((r) => setTimeout(r, ms));
export async function exists(path: string): Promise<boolean> {
  try {
    await Deno.stat(path);
    return true;
  } catch (e) {
    if (e instanceof Deno.errors.NotFound) return false;
    throw e;
  }
}
async function stop(child: Deno.ChildProcess): Promise<void> {
  try {
    child.kill("SIGTERM");
  } catch (error) {
    if (!(error instanceof Deno.errors.NotFound || error instanceof TypeError)) throw error;
  }
  const forced = setTimeout(() => {
    try {
      child.kill("SIGKILL");
    } catch {
      // The process exited before the signal reached it.
    }
  }, 12_000);
  try {
    await child.status;
  } finally {
    clearTimeout(forced);
  }
}

export function scenarioDir(name: string) {
  return Effect.acquireRelease(
    Effect.promise(async () => {
      const dir = resolve(root(), name);
      await Deno.mkdir(dir, { recursive: true });
      return dir;
    }),
    (dir) =>
      Effect.promise(async () => {
        if (!keep) await Deno.remove(dir, { recursive: true });
      }),
  );
}
/** Where a Go agent is: the built `agentd` (`AGENTD_BIN`, else `go build` into the run's root once). */
let agentd: Promise<string> | undefined;
function agentdBinary(): Promise<string> {
  return agentd ??= (async () => {
    const given = Deno.env.get("AGENTD_BIN");
    if (given) return given;
    const out = `${root()}/agentd`;
    const built = await new Deno.Command("go", {
      args: ["build", "-o", out, "./cmd/agentd"],
      cwd: "server",
      signal: AbortSignal.timeout(120_000),
    }).output();
    assert.equal(built.code, 0, `go build agentd: ${new TextDecoder().decode(built.stderr)}`);
    return out;
  })();
}

/**
 * agentd with a fresh Ed25519 issuer and one registered schema per app. On restart, reuse the
 * directory to reopen the same SQLite databases. Tickets
 * are minted per request kind by `mint`. `extra` is merged into the agent config.
 */
export function startGoAgent(dir: string, extra: Record<string, unknown> = {}) {
  return Effect.gen(function* () {
    const bin = yield* Effect.promise(agentdBinary);
    const issuer = yield* Effect.promise(async () => {
      for (const sub of ["dbs", "keys", "logs"]) await Deno.mkdir(`${dir}/${sub}`, { recursive: true });
      for (const app of apps) {
        await Deno.mkdir(`${dir}/schemas/${app}`, { recursive: true });
        await Deno.writeTextFile(
          `${dir}/schemas/${app}/v1.json`,
          JSON.stringify(withStorage(schema, layoutOf(app))),
        );
      }
      const issuer = await generateIssuer();
      await Deno.writeTextFile(`${dir}/keys/keys.json`, issuer.keysFile);
      await Deno.writeTextFile(
        `${dir}/agentd.json`,
        JSON.stringify({
          listen: "127.0.0.1:0",
          vm: "vm-local",
          db_dir: `${dir}/dbs`,
          create_dbs: true,
          keys_file: `${dir}/keys/keys.json`,
          schemas_dir: `${dir}/schemas`,
          clock_skew: "5s",
          max_ticket_ttl: "1h",
          default_timeout: "5s",
          max_timeout: "30s",
          drain_timeout: "2s",
          shutdown_budget: "10s",
          log_file: `${dir}/logs/agentd.log`,
          ...extra,
        }),
      );
      return issuer;
    });
    const addrFile = `${dir}/agentd.addr`;
    yield* Effect.promise(async () => {
      if (await exists(addrFile)) await Deno.remove(addrFile);
    });
    const child = yield* Effect.acquireRelease(
      Effect.sync(() =>
        new Deno.Command(bin, {
          args: ["-config", `${dir}/agentd.json`, "-addr-file", addrFile],
          stdin: "null",
          stdout: "piped",
          stderr: "piped",
        }).spawn()
      ),
      (child) => Effect.promise(() => stop(child)),
    );
    const output = child.output();
    let exited = false;
    void child.status.then(() => void (exited = true));
    yield* Effect.addFinalizer((exit) =>
      Effect.promise(async () => {
        await stop(child);
        const out = await output;
        if (Exit.isFailure(exit)) {
          const log = await Deno.readTextFile(`${dir}/logs/agentd.log`).catch(() => "");
          console.error(
            `agentd diagnostics: ${new TextDecoder().decode(out.stderr).slice(-2000)}${log.slice(-4000)}`,
          );
        }
      })
    );
    const deadline = Date.now() + 30_000;
    let base = "";
    while (!base) {
      if (exited) {
        const out = yield* Effect.promise(() => output);
        throw new Error(`agentd exited ${out.code}: ${new TextDecoder().decode(out.stderr)}`);
      }
      const line = yield* Effect.promise(() => Deno.readTextFile(addrFile).catch(() => ""));
      if (line.includes("\n")) base = `http://${line.split("\n")[0].trim()}`;
      else {
        assert.ok(Date.now() < deadline, "agentd start timeout");
        yield* Effect.sleep("50 millis");
      }
    }
    /** A ticket for `app`'s database: read for a query, write for a mutation (write does not imply read). */
    const mint = (app: string, kind: "query" | "mutation") => {
      const iat = Math.floor(Date.now() / 1000) - 1;
      return mintTicket(issuer.key, {
        kid: issuer.kid,
        tid: TENANT,
        dbid: `${TENANT}:${app}`,
        vm: "vm-local",
        epoch: 1,
        sub: "e2e",
        perms: kind === "query" ? PERM_READ : PERM_WRITE,
        iat,
        exp: iat + 600,
      });
    };
    return { base, mint };
  });
}

export type GoAgent = Effect.Effect.Success<ReturnType<typeof startGoAgent>>;
export type Client = ReturnType<typeof createClient<typeof functions>>;

export function client(server: GoAgent, app: string = apps[0]): Client {
  return createClient({
    functions,
    schema: withStorage(schema, layoutOf(app)),
    tenant: TENANT,
    app,
    timeoutMs: 15_000,
    endpoint: server.base,
    token: (kind) => server.mint(app, kind),
  });
}
export const run = Effect.runPromise;
export async function remoteError<A>(effect: Effect.Effect<A, ClientError>, status: number, tag: string) {
  const result = await run(Effect.either(effect));
  assert.ok(Either.isLeft(result), `Expected ${status} ${tag}`);
  assert.equal(result.left._tag, "RemoteError");
  assert.equal(result.left.status, status);
  assert.equal(result.left.remoteTag, tag);
  return { status: result.left.status, tag: result.left.remoteTag };
}
export async function play(c: Client, cells: readonly number[], suffix = "") {
  const people = { xPlayer: players.xPlayer + suffix, oPlayer: players.oPlayer + suffix };
  const { gameId } = await run(c.mutation("createGame", people));
  let game = await run(c.query("getGame", { gameId }));
  assert.ok(game);
  for (const [i, cell] of cells.entries()) {
    const written: import("../../../examples/tic-tac-toe/rules.ts").Game | null = await run(
      c.mutation("makeMove", {
        gameId,
        playerId: i % 2 === 0 ? people.xPlayer : people.oPlayer,
        cell,
        expectedVersion: game._version,
      }),
    );
    game = await run(c.query("getGame", { gameId }));
    assert.deepEqual(game, written, "read-after-write");
    assert.ok(game);
  }
  return game;
}
const abort = new AbortController();
let signals = false;
/** One scenario, run in its own scope. */
export function test(name: string, body: () => Effect.Effect<void, unknown, Scope.Scope>) {
  if (!signals) {
    for (const signal of ["SIGINT", "SIGTERM"] as const) Deno.addSignalListener(signal, () => abort.abort());
    signals = true;
  }
  Deno.test(titled(name), async () => {
    abort.signal.throwIfAborted();
    await Effect.runPromise(Effect.scoped(body()), { signal: abort.signal });
  });
}
