import { describe, it, expect, beforeEach } from "vitest";
import {
  addEntry,
  createEntry,
  loadHistory,
  saveHistory,
  clearHistoryStorage,
} from "./history";
import type { HistoryEntry } from "./history";

describe("addEntry", () => {
  it("prepends a new entry (most recent first)", () => {
    const existing = [createEntry("1+1", "2")];
    const next = addEntry(existing, createEntry("2+2", "4"));
    expect(next[0].expression).toBe("2+2");
    expect(next[1].expression).toBe("1+1");
    expect(next).toHaveLength(2);
  });

  it("caps at 50 entries", () => {
    let entries: HistoryEntry[] = [];
    for (let i = 0; i < 60; i++) {
      entries = addEntry(entries, createEntry(`${i}`, `${i}`));
    }
    expect(entries).toHaveLength(50);
    // Most recent (i=59) should be first
    expect(entries[0].expression).toBe("59");
  });

  it("does not mutate the original array", () => {
    const original = [createEntry("1+1", "2")];
    addEntry(original, createEntry("2+2", "4"));
    expect(original).toHaveLength(1);
  });
});

describe("createEntry", () => {
  it("creates an entry with expression, result, id, and timestamp", () => {
    const entry = createEntry("2+2", "4");
    expect(entry.expression).toBe("2+2");
    expect(entry.result).toBe("4");
    expect(entry.id).toBeTruthy();
    expect(typeof entry.timestamp).toBe("number");
  });

  it("generates unique ids", () => {
    const a = createEntry("1", "1");
    const b = createEntry("2", "2");
    expect(a.id).not.toBe(b.id);
  });
});

describe("localStorage round-trip", () => {
  beforeEach(() => {
    clearHistoryStorage();
  });

  it("returns empty array when nothing is stored", () => {
    expect(loadHistory()).toEqual([]);
  });

  it("saves and loads entries", () => {
    const entries = [
      createEntry("2+2", "4"),
      createEntry("sqrt(16)", "4"),
    ];
    saveHistory(entries);
    const loaded = loadHistory();
    expect(loaded).toHaveLength(2);
    expect(loaded[0].expression).toBe("2+2");
    expect(loaded[1].expression).toBe("sqrt(16)");
  });

  it("clears all entries", () => {
    saveHistory([createEntry("2+2", "4")]);
    clearHistoryStorage();
    expect(loadHistory()).toEqual([]);
  });

  it("returns empty array on corrupt JSON", () => {
    localStorage.setItem("calculator-history", "not valid json{{{");
    expect(loadHistory()).toEqual([]);
  });

  it("returns empty array when stored value is not an array", () => {
    localStorage.setItem("calculator-history", JSON.stringify({ not: "array" }));
    expect(loadHistory()).toEqual([]);
  });
});
