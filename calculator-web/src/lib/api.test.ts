import { describe, it, expect, vi, beforeEach } from "vitest";
import { calculate } from "./api";

describe("calculate", () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it("returns a success response", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({ json: async () => ({ ok: true, result: "14" }) }),
    );
    const resp = await calculate("2 + 3 * 4");
    expect(resp.ok).toBe(true);
    if (resp.ok) expect(resp.result).toBe("14");
  });

  it("returns a domain error response", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        json: async () => ({
          ok: false,
          error: { type: "domain", message: "division by zero" },
        }),
      }),
    );
    const resp = await calculate("1/0");
    expect(resp.ok).toBe(false);
    if (!resp.ok) expect(resp.error.type).toBe("domain");
  });

  it("returns a syntax error response with position", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        json: async () => ({
          ok: false,
          error: { type: "syntax", message: "unexpected token", position: 4 },
        }),
      }),
    );
    const resp = await calculate("2 + + 3");
    if (!resp.ok) expect(resp.error.position).toBe(4);
  });

  it("sends a POST with the expression in the body", async () => {
    const mock = vi.fn().mockResolvedValue({
      json: async () => ({ ok: true, result: "5" }),
    });
    vi.stubGlobal("fetch", mock);
    await calculate("2+3");
    expect(mock).toHaveBeenCalledWith(
      "/api/calculate",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ expression: "2+3", angleMode: "deg" }),
      }),
    );
  });

  it("sends the angleMode when rad is requested", async () => {
    const mock = vi.fn().mockResolvedValue({
      json: async () => ({ ok: true, result: "1" }),
    });
    vi.stubGlobal("fetch", mock);
    await calculate("cos(0)", "rad");
    expect(mock).toHaveBeenCalledWith(
      "/api/calculate",
      expect.objectContaining({
        body: JSON.stringify({ expression: "cos(0)", angleMode: "rad" }),
      }),
    );
  });

  it("returns a network error when fetch rejects (server down)", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("fetch failed")));
    const resp = await calculate("2+3");
    expect(resp.ok).toBe(false);
    if (!resp.ok) {
      expect(resp.error.type).toBe("network");
      expect(resp.error.message).toMatch(/unable to reach/i);
    }
  });

  it("returns a network error when the response is not JSON (e.g. proxy 502)", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        status: 502,
        json: async () => {
          throw new SyntaxError("Unexpected token < in JSON");
        },
      }),
    );
    const resp = await calculate("2+3");
    expect(resp.ok).toBe(false);
    if (!resp.ok) {
      expect(resp.error.type).toBe("network");
      expect(resp.error.message).toMatch(/HTTP 502/);
    }
  });
});
