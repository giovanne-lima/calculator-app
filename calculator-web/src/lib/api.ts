import type { CalculateResponse } from "./types";

const API_BASE = "/api";

// calculate posts an expression to the backend evaluator and returns the
// discriminated success/error contract.
export async function calculate(expression: string): Promise<CalculateResponse> {
  const res = await fetch(`${API_BASE}/calculate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ expression }),
  });
  return (await res.json()) as CalculateResponse;
}
