import { createPromiseClient } from "../sdk/client.ts";
import { generateIssuer, mintTicket, PERM_READ, PERM_WRITE } from "../sdk/ticket.ts";
import { functions } from "../examples/tic-tac-toe/functions.ts";
import { schema } from "../examples/tic-tac-toe/schema.ts";

const [command, argument, ...extra] = Deno.args;
const dir = ".mansio";
const tenant = "local";
const app = "tic-tac-toe";
const vm = "vm-local";
const endpoint = "http://127.0.0.1:7070";

if (command === "init" && argument === undefined) {
  // Creating the directory without recursive mode protects an existing database and keys.
  await Deno.mkdir(dir, { mode: 0o700 });
  await Deno.mkdir(`${dir}/dbs`);
  await Deno.mkdir(`${dir}/schemas/${app}`, { recursive: true });
  const issuer = await generateIssuer();
  await Deno.writeFile(
    `${dir}/issuer.pkcs8`,
    new Uint8Array(await crypto.subtle.exportKey("pkcs8", issuer.key)),
    { mode: 0o600, createNew: true },
  );
  await Deno.writeTextFile(`${dir}/keys.json`, issuer.keysFile);
  await Deno.writeTextFile(`${dir}/schemas/${app}/v1.json`, JSON.stringify(schema));
  await Deno.writeTextFile(
    `${dir}/agentd.json`,
    JSON.stringify(
      {
        listen: new URL(endpoint).host,
        vm,
        db_dir: "dbs",
        create_dbs: true,
        keys_file: "keys.json",
        schemas_dir: "schemas",
      },
      null,
      2,
    ) + "\n",
  );
} else if (
  (command === "create" && argument === undefined) || (command === "get" && argument && !extra.length)
) {
  const key = await crypto.subtle.importKey(
    "pkcs8",
    await Deno.readFile(`${dir}/issuer.pkcs8`),
    "Ed25519",
    false,
    ["sign"],
  );
  const client = createPromiseClient({
    functions,
    schema,
    tenant,
    app,
    endpoint,
    token: (kind) => {
      const iat = Math.floor(Date.now() / 1000);
      return mintTicket(key, {
        kid: "k1",
        tid: tenant,
        dbid: `${tenant}:${app}`,
        vm,
        epoch: 1,
        sub: "local-demo",
        perms: kind === "query" ? PERM_READ : PERM_WRITE,
        iat,
        exp: iat + 60,
      });
    },
  });
  if (command === "create") {
    const { gameId } = await client.mutation("createGame", { xPlayer: "alice", oPlayer: "bob" });
    console.log(gameId);
  } else {
    console.log(JSON.stringify(await client.query("getGame", { gameId: argument! }), null, 2));
  }
} else {
  console.error("usage: deno task demo init | create | get GAME_ID");
  Deno.exitCode = 2;
}
