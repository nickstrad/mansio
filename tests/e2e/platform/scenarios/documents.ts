import {
  apps,
  assert,
  client,
  Effect,
  players,
  remoteError,
  run,
  scenarioDir,
  startGoAgent,
  test,
} from "../harness.ts";
import { moves } from "../seed.ts";

test("documents persist and can be queried after restarting agentd", () =>
  Effect.gen(function* () {
    const dir = yield* scenarioDir("documents");
    const saved = yield* Effect.scoped(Effect.gen(function* () {
      const server = yield* startGoAgent(dir);
      return yield* Effect.promise(() =>
        Promise.all(apps.map(async (app) => {
          const c = client(server, app);
          const { gameId } = await run(c.mutation("createGame", players));
          let game = await run(c.query("getGame", { gameId }));
          assert.ok(game);
          assert.ok(Number.isSafeInteger(game._version) && game._version >= 1);
          assert.equal(typeof game._creationTime, "number");
          for (const [i, cell] of moves.X.slice(0, 3).entries()) {
            const before: number = game._version;
            const written: import("../../../../examples/tic-tac-toe/rules.ts").Game | null = await run(
              c.mutation("makeMove", {
                gameId,
                playerId: i % 2 === 0 ? players.xPlayer : players.oPlayer,
                cell,
                expectedVersion: before,
              }),
            );
            game = await run(c.query("getGame", { gameId }));
            assert.deepEqual(game, written);
            assert.ok(game);
            assert.ok(game._version > before);
          }
          await remoteError(
            c.mutation("makeMove", {
              gameId,
              playerId: players.oPlayer,
              cell: moves.X[3],
              expectedVersion: 1,
            }),
            409,
            "ConflictError",
          );
          await remoteError(
            c.mutation("createGame", {
              ...players,
              xPlayer: 42 as unknown as string,
            }),
            400,
            "SchemaError",
          );
          return { app, gameId, game };
        }))
      );
    }));
    const restarted = yield* startGoAgent(dir, { create_dbs: false });
    yield* Effect.promise(async () => {
      for (const { app, gameId, game } of saved) {
        const c = client(restarted, app);
        assert.deepEqual(await run(c.query("getGame", { gameId })), game);
        assert.deepEqual(await run(c.mutation("deleteGame", { gameId })), { deleted: true });
        assert.equal(await run(c.query("getGame", { gameId })), null);
      }
    });
  }));
