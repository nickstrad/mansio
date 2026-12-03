import { order, SEED } from "./seed.ts";

const dir = await Deno.makeTempDir({ prefix: "mansio-e2e-" });
console.log(`order=${order.join(",")} seed=${SEED}`);
try {
  const args = Deno.args[0] === "--" ? Deno.args.slice(1) : Deno.args;
  const child = new Deno.Command(Deno.execPath(), {
    args: ["test", "-A", ...args, "tests/e2e/platform/suite_test.ts"],
    env: { E2E_ROOT: dir, PROP_SEED: String(SEED) },
    stdin: "null",
    stdout: "inherit",
    stderr: "inherit",
  }).spawn();
  const stop = () => {
    try {
      child.kill("SIGTERM");
    } catch (error) {
      if (!(error instanceof Deno.errors.NotFound || error instanceof TypeError)) throw error;
    }
  };
  Deno.addSignalListener("SIGINT", stop);
  Deno.addSignalListener("SIGTERM", stop);
  try {
    Deno.exitCode = (await child.status).code;
  } finally {
    Deno.removeSignalListener("SIGINT", stop);
    Deno.removeSignalListener("SIGTERM", stop);
  }
} finally {
  if (Deno.env.get("E2E_KEEP") === "1") console.error(`Test files retained at ${dir}`);
  else await Deno.remove(dir, { recursive: true });
}
