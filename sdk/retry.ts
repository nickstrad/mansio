/** Retry decisions, capped jittered backoff, and a budget shared by SDK calls. */

export interface RetryPolicy {
  /** Total attempts of one request, including the first; 1 = never retry. */
  readonly maxAttempts: number;
  /** First backoff, ms. */
  readonly baseMs: number;
  /** Cap on a jittered backoff, ms (a server hint may exceed it). */
  readonly maxMs: number;
}

export const DEFAULT_RETRY: RetryPolicy = { maxAttempts: 3, baseMs: 50, maxMs: 5_000 };

/** Longest Retry-After honored, ms (mansio-server `front.MaxRetryAfter`: one minute). */
export const MAX_RETRY_AFTER_MS = 60_000;

/** Most reroutes (re-resolves, fresh tickets) of one call. */
export const DEFAULT_MAX_REROUTES = 5;

/**
 * The wait before attempt `attempt + 1` (attempt 1 just failed): full jitter over the capped exponential
 * backoff, never below the server's hint. `u` is a uniform draw in [0, 1).
 */
export function backoff(policy: RetryPolicy, attempt: number, hintMs: number, u: number): number {
  const ceiling = Math.min(policy.maxMs, policy.baseMs * 2 ** Math.max(0, attempt - 1));
  return Math.max(hintMs, Math.floor(u * ceiling));
}

/** The server's Retry-After header (whole seconds) as ms; anything unparsable is no hint (0). */
export function retryAfterMs(header: string | null): number {
  if (header === null || !/^\d+$/.test(header.trim())) return 0;
  return Math.min(Number(header.trim()) * 1000, MAX_RETRY_AFTER_MS);
}

/** The windowed retry budget. Safe to share between clients. */
export class RetryBudget {
  private spent = 0;
  constructor(readonly ratio = 0.1, readonly burst = 10) {}
  /** Records a first attempt: refills the bucket by `ratio`. */
  first(): void {
    this.spent = Math.max(this.spent - this.ratio, 0);
  }
  /** Takes one retry token, if there is one. */
  tryRetry(): boolean {
    if (this.spent + 1 > this.burst + 1e-9) return false;
    this.spent++;
    return true;
  }
}

/** What the client does after one answer. */
export type Step = "done" | "fail" | "retry" | "reroute";

/** The code of an attempt that got no answer (connect failure, reset, unreadable body). */
export const TRANSPORT = "transport";

/** The next step after an answer with wire tag `code` (`"ok"` for a 200). */
export function decide(code: string): Step {
  switch (code) {
    case "ok":
      return "done";
    case "shed":
    case "unavailable":
    case "aborted":
      return "retry";
    case "wrong_owner":
    case "fenced":
    case "ticket_invalid":
    case TRANSPORT:
      return "reroute";
  }
  return "fail";
}

/** Whether a mutation that ended with `code` may have committed (the caller is told; the requestId is safe to reuse). */
export function mayHaveApplied(code: string): boolean {
  return code === TRANSPORT || code === "expired";
}

/** X-Timeout-Ms for `remaining` ms left: a little less, so the server answers before the client gives up. */
export function timeoutHeader(remainingMs: number): number {
  return Math.max(1, Math.floor(remainingMs - Math.min(remainingMs / 10, 100)));
}
