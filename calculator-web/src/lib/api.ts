import type { CalculateResponse, AngleMode } from "./types";

const API_BASE = "/api";

// calculate posts an expression to the backend evaluator and returns the
// discriminated success/error contract.
//
// It never throws: network failures and unparseable responses are returned as
// error responses (type "network"), so the caller can render every failure
// mode uniformly instead of catching at the call site.
export async function calculate(
  expression: string,
  angleMode: AngleMode = "deg",
): Promise<CalculateResponse> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE}/calculate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ expression, angleMode }),
    });
  } catch {
    // fetch rejects only on network-level failure (server down, DNS, offline).
    return {
      ok: false,
      error: {
        type: "network",
        message: "Unable to reach the calculator service. Is the server running?",
      },
    };
  }

  // The backend always returns JSON, but a reverse proxy or gateway (502/503)
  // may serve an HTML error page instead. Guard the parse so that becomes a
  // clean error rather than an uncaught exception.
  let body: unknown;
  try {
    body = await res.json();
  } catch {
    return {
      ok: false,
      error: {
        type: "network",
        message: `The service returned an unexpected response (HTTP ${res.status}).`,
      },
    };
  }

  return body as CalculateResponse;
}
