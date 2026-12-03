import assert from "node:assert/strict";
import {
  decide,
  DEFAULT_MAX_REROUTES,
  DEFAULT_RETRY,
  MAX_RETRY_AFTER_MS,
  mayHaveApplied,
  retryAfterMs,
  RetryBudget,
} from "../../sdk/retry.ts";

interface Vector {
  readonly name: string;
  readonly from: "agent";
  readonly code: string;
  readonly status: number;
  readonly retryAfter: boolean;
  readonly action: "done" | "retry" | "reroute" | "fail";
  readonly budget: "" | "every" | "after_first";
  readonly mayHaveApplied: boolean;
}

const file = JSON.parse(
  await Deno.readTextFile(new URL("../../ir/vectors/retry.json", import.meta.url)),
) as {
  readonly policy: Record<string, number>;
  readonly vectors: readonly Vector[];
};

Deno.test("retry contract: the SDK's defaults are the contract's", () => {
  const budget = new RetryBudget();
  assert.deepEqual({
    maxAttempts: DEFAULT_RETRY.maxAttempts,
    maxReroutes: DEFAULT_MAX_REROUTES,
    backoffBaseMs: DEFAULT_RETRY.baseMs,
    backoffMaxMs: DEFAULT_RETRY.maxMs,
    maxRetryAfterMs: MAX_RETRY_AFTER_MS,
    budgetRatio: budget.ratio,
    budgetBurst: budget.burst,
  }, file.policy);
  assert.equal(retryAfterMs("3600"), file.policy.maxRetryAfterMs, "a longer hint is capped");
});

Deno.test("retry contract: every vector's step, budget and may-have-applied", () => {
  assert.ok(file.vectors.length > 0);
  for (const v of file.vectors) {
    const step = decide(v.code);
    assert.equal(step, v.action, v.name);
    const charged = step === "retry" ? "every" : step === "reroute" ? "after_first" : "";
    assert.equal(charged, v.budget, `${v.name}: budget`);
    // The SDK reports may-have-applied on Unavailable only: for the answers that are not a server-decided
    // failure (RemoteError). `internal` reaches the SDK as a 5xx RemoteError, which carries no such flag.
    if (v.from === "agent" && v.code !== "ok" && v.code !== "internal") {
      assert.equal(mayHaveApplied(v.code), v.mayHaveApplied, `${v.name}: mayHaveApplied`);
    }
  }
});
