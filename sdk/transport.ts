/** Send IR to one agentd endpoint, with bounded retries and the same request ID on every attempt. */
import { Effect } from "effect";
import { RemoteError, Unavailable } from "../core/errors.ts";
import { canonical } from "../core/ir/json.ts";
import type { Kind, Request, Response } from "../core/ir/types.ts";
import {
  backoff,
  decide,
  DEFAULT_MAX_REROUTES,
  DEFAULT_RETRY,
  mayHaveApplied as codeMayHaveApplied,
  retryAfterMs,
  RetryBudget,
  type RetryPolicy,
  timeoutHeader,
  TRANSPORT,
} from "./retry.ts";

/** Where one attempt goes. */
export interface Target {
  /** The full `/v1/ops` URL. */
  readonly url: string;
  readonly token: string;
}

export interface Router {
  /** The target for a request of `kind`. */
  route(kind: Kind): Promise<Target>;
  /** After `code` from `target`: drop what is stale. False = nothing to try instead. */
  reroute(target: Target, code: string): boolean;
}

export interface TransportOptions {
  readonly router: Router;
  readonly retry?: RetryPolicy;
  readonly budget?: RetryBudget;
  readonly maxReroutes?: number;
  readonly fetch?: typeof fetch;
  readonly now?: () => number;
  readonly random?: () => number;
  readonly sleep?: (ms: number) => Effect.Effect<void>;
}

/** Per call: the trace id, the absolute deadline (ms, on `now`'s clock) and the handler's name, if any. */
export interface CallContext {
  readonly traceId: string;
  readonly deadline: number;
  readonly handler?: string;
}

export type Send = (
  request: Request,
  call: CallContext,
) => Effect.Effect<Response, RemoteError | Unavailable>;

/** One attempt's answer, as the loop sees it. */
interface Answer {
  readonly code: string; // "ok", a wire tag, or TRANSPORT
  readonly status: number;
  readonly body?: Record<string, unknown>;
  readonly retryAfterMs: number;
  readonly message: string;
}

function answerOf(status: number, body: unknown, header: string | null): Answer {
  const record = body !== null && typeof body === "object" ? body as Record<string, unknown> : undefined;
  if (status === 200 && record && Array.isArray(record.result)) {
    return { code: "ok", status, body: record, retryAfterMs: 0, message: "ok" };
  }
  const error = record?.error as { tag?: unknown; message?: unknown } | undefined;
  if (!error || typeof error.tag !== "string") {
    return {
      code: TRANSPORT,
      status,
      retryAfterMs: 0,
      message: `HTTP ${status} answer without an error tag`,
    };
  }
  return {
    code: error.tag,
    status,
    body: record,
    retryAfterMs: retryAfterMs(header),
    message: typeof error.message === "string" ? error.message : error.tag,
  };
}

function remoteErrorOf(answer: Answer): RemoteError {
  const error = (answer.body?.error ?? {}) as { op?: unknown; fields?: unknown };
  return new RemoteError({
    status: answer.status,
    remoteTag: answer.code,
    message: answer.message,
    ...(typeof error.op === "number" ? { op: error.op } : {}),
    ...(error.fields && typeof error.fields === "object"
      ? { fields: error.fields as Record<string, unknown> }
      : {}),
  });
}

/** The sender for one client. Its budget is shared by every call (and may be shared across clients). */
export function makeTransport(options: TransportOptions): Send {
  const policy = options.retry ?? DEFAULT_RETRY;
  const budget = options.budget ?? new RetryBudget();
  const maxReroutes = options.maxReroutes ?? DEFAULT_MAX_REROUTES;
  const fetchFn = options.fetch ?? globalThis.fetch;
  const now = options.now ?? Date.now;
  const random = options.random ?? Math.random;
  const sleep = options.sleep ?? ((ms: number) => Effect.sleep(ms));

  const attempt = (target: Target, body: string, call: CallContext): Effect.Effect<Answer> =>
    Effect.promise(async () => {
      const remaining = call.deadline - now();
      try {
        const response = await fetchFn(target.url, {
          method: "POST",
          headers: {
            "content-type": "application/json",
            authorization: `Bearer ${target.token}`,
            "x-trace-id": call.traceId,
            "x-timeout-ms": String(timeoutHeader(remaining)),
            ...(call.handler === undefined ? {} : { "x-mansio-handler": call.handler }),
          },
          body,
          signal: AbortSignal.timeout(Math.max(1, remaining)),
        });
        const text = await response.text();
        let parsed: unknown;
        try {
          parsed = JSON.parse(text);
        } catch {
          return { code: TRANSPORT, status: response.status, retryAfterMs: 0, message: "unreadable answer" };
        }
        return answerOf(response.status, parsed, response.headers.get("retry-after"));
      } catch (cause) {
        return { code: TRANSPORT, status: 0, retryAfterMs: 0, message: String(cause) };
      }
    });

  return (request, call) =>
    Effect.gen(function* () {
      const body = canonical(request);
      const mutation = request.kind === "mutation";
      budget.first();
      let reroutes = 0, retries = 0;
      let mayHaveApplied = false;
      let last: Answer | undefined;
      const unavailable = (code: string, message: string, status?: number) =>
        new Unavailable({ code, message, mayHaveApplied, ...(status ? { status } : {}) });
      for (;;) {
        const routed = yield* Effect.either(Effect.tryPromise({
          try: () => options.router.route(request.kind),
          catch: String,
        }));
        const target = routed._tag === "Right" ? routed.right : undefined;
        if (now() >= call.deadline) {
          return yield* unavailable(
            "deadline",
            `the call's deadline passed before sending; last ${last?.code ?? "none"}`,
          );
        }
        const answer = routed._tag === "Right"
          ? yield* attempt(routed.right, body, call)
          : { code: TRANSPORT, status: 0, retryAfterMs: 0, message: routed.left };
        last = answer;
        const hint = answer.retryAfterMs;
        if (mutation && target && codeMayHaveApplied(answer.code)) mayHaveApplied = true;
        const step = target ? decide(answer.code) : "retry";
        if (step === "done") return answer.body as unknown as Response;
        if (step === "fail") {
          return answer.code === "expired"
            ? yield* unavailable(answer.code, answer.message, answer.status)
            : yield* remoteErrorOf(answer);
        }
        if (now() >= call.deadline) {
          return yield* unavailable("deadline", `the call's deadline passed; last answer ${answer.code}`);
        }

        let wait: number;
        if (step === "reroute") {
          const code = last.code;
          if (target && !options.router.reroute(target, code)) {
            return code === "ticket_invalid"
              ? yield* remoteErrorOf(last)
              : yield* unavailable(code, last.message, last.status || undefined);
          }
          // The first reconnect or ticket refresh is free; later ones spend a retry token.
          if (reroutes >= maxReroutes || (reroutes >= 1 && target !== undefined && !budget.tryRetry())) {
            return yield* unavailable(code, last.message, last.status || undefined);
          }
          reroutes++;
          wait = backoff(policy, reroutes, hint, random());
        } else {
          if (retries + 1 >= policy.maxAttempts || !budget.tryRetry()) {
            return yield* unavailable(last.code, last.message, last.status || undefined);
          }
          retries++;
          wait = backoff(policy, retries, hint, random());
        }
        if (now() + wait >= call.deadline) {
          return yield* unavailable(
            last.code,
            `${last.message} (no time left to retry)`,
            last.status || undefined,
          );
        }
        yield* sleep(wait);
      }
    });
}

// ===========================================================================
// Routers
// ===========================================================================

/** The token for a request: a fixed string, or a function (e.g. a ticket minter) asked per kind. */
export type TokenSource = string | ((kind: Kind) => string | Promise<string>);

/**
 * One endpoint, one token source. `endpoint` is the base URL the server serves `/v1/ops` under
 * (for example `http://localhost:7070`). A function token is
 * cached per kind and asked again after `ticket_invalid` (once per request, through `reroute`).
 */
export function staticRouter(endpoint: string, token: TokenSource): Router {
  const url = `${endpoint.replace(/\/+$/, "")}/v1/ops`;
  const cached = new Map<Kind, Promise<string>>();
  return {
    route: async (kind) => {
      if (typeof token === "string") return { url, token };
      let pending = cached.get(kind);
      if (!pending) {
        pending = Promise.resolve(token(kind));
        cached.set(kind, pending);
        pending.catch(() => cached.delete(kind));
      }
      return { url, token: await pending };
    },
    // No answer: try the same endpoint again. A refused ticket: ask the token function again.
    reroute: (_target, code) => {
      if (code !== "ticket_invalid" || typeof token === "string") return code === TRANSPORT;
      cached.clear();
      return true;
    },
  };
}
