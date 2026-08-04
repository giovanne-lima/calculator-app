// Calculation history — client-side persistence via localStorage.
//
// The backend is stateless; history is a UI convenience stored locally in the
// browser. Only successful calculations are recorded. The pure array logic
// (addEntry) is separated from storage so it is trivially testable.

import type { AngleMode } from "./types";

export interface HistoryEntry {
  id: string;
  expression: string;
  result: string;
  timestamp: number;
  // Optional for backward compatibility with entries saved before the toggle
  // existed; absent is treated as degrees (the prior default).
  angleMode?: AngleMode;
}

const STORAGE_KEY = "calculator-history";
const MAX_ENTRIES = 50;

// Prepend a new entry and cap the list at MAX_ENTRIES (most recent first).
export function addEntry(
  entries: HistoryEntry[],
  entry: HistoryEntry,
): HistoryEntry[] {
  return [entry, ...entries].slice(0, MAX_ENTRIES);
}

// Create a history entry with a unique id and current timestamp.
export function createEntry(
  expression: string,
  result: string,
  angleMode: AngleMode,
): HistoryEntry {
  return {
    id: crypto.randomUUID(),
    expression,
    result,
    angleMode,
    timestamp: Date.now(),
  };
}

// Load history from localStorage. Returns [] on any error (missing key,
// corrupt JSON, unavailable storage) so the UI always has a valid array.
export function loadHistory(): HistoryEntry[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed as HistoryEntry[];
  } catch {
    return [];
  }
}

// Persist history to localStorage. Fails silently if storage is unavailable
// (private mode, quota exceeded) — history just won't survive a reload.
export function saveHistory(entries: HistoryEntry[]): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(entries));
  } catch {
    // ignore — non-critical feature
  }
}

// Remove all history from localStorage.
export function clearHistoryStorage(): void {
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    // ignore
  }
}
