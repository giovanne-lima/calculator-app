import { useRef, useState, useEffect } from "react";
import { Display } from "./Display";
import { ButtonGrid } from "./ButtonGrid";
import { History } from "./History";
import * as T from "../lib/transforms";
import { calculate } from "../lib/api";
import {
  loadHistory,
  saveHistory,
  clearHistoryStorage,
  addEntry,
  createEntry,
} from "../lib/history";
import type { HistoryEntry } from "../lib/history";
import type { CalculateResponse, AngleMode } from "../lib/types";

interface DisplayError {
  type: string;
  message: string;
  position?: number;
}

export function Calculator() {
  const [expression, setExpression] = useState("");
  const [result, setResult] = useState<string | null>(null);
  const [error, setError] = useState<DisplayError | null>(null);
  const [loading, setLoading] = useState(false);
  const [history, setHistory] = useState<HistoryEntry[]>(() => loadHistory());
  const [angleMode, setAngleMode] = useState<AngleMode>("deg");
  const inputRef = useRef<HTMLInputElement>(null);
  const pendingCursor = useRef<{ start: number; end: number } | null>(null);

  // After a button transform re-renders the input value, restore the cursor.
  useEffect(() => {
    if (pendingCursor.current && inputRef.current) {
      inputRef.current.selectionStart = pendingCursor.current.start;
      inputRef.current.selectionEnd = pendingCursor.current.end;
      inputRef.current.focus();
      pendingCursor.current = null;
    }
  }, [expression]);

  function applyTransform(fn: (s: T.CursorState) => T.CursorState) {
    const el = inputRef.current;
    if (!el) return;
    const next = fn(T.fromInput(el));
    setExpression(next.value);
    pendingCursor.current = { start: next.start, end: next.end };
    setResult(null);
    setError(null);
  }

  function handleInputChange(e: React.ChangeEvent<HTMLInputElement>) {
    // Raw keyboard input passes through; the backend validates.
    setExpression(e.target.value);
    setResult(null);
    setError(null);
  }

  async function handleSubmit() {
    if (!expression.trim() || loading) return;
    setLoading(true);
    setError(null);
    setResult(null);

    // calculate() never throws — every failure is a typed response.
    const resp: CalculateResponse = await calculate(expression, angleMode);
    if (resp.ok) {
      setResult(resp.result);
      const entry = createEntry(expression, resp.result, angleMode);
      setHistory((prev) => {
        const next = addEntry(prev, entry);
        saveHistory(next);
        return next;
      });
    } else {
      setError(resp.error);
    }
    setLoading(false);
  }

  function handleSelectHistory(entry: HistoryEntry) {
    setExpression(entry.expression);
    // Restore the mode used for this calculation so the result reproduces.
    setAngleMode(entry.angleMode ?? "deg");
    setResult(null);
    setError(null);
    // Place the cursor at the end of the restored expression.
    pendingCursor.current = {
      start: entry.expression.length,
      end: entry.expression.length,
    };
  }

  function handleClearHistory() {
    setHistory([]);
    clearHistoryStorage();
  }

  function handleClear() {
    setExpression("");
    setResult(null);
    setError(null);
    inputRef.current?.focus();
  }

  return (
    <div className="calculator">
      <Display
        expression={expression}
        result={result}
        error={error}
        loading={loading}
        angleMode={angleMode}
        onToggleAngleMode={() =>
          setAngleMode((m) => (m === "deg" ? "rad" : "deg"))
        }
        inputRef={inputRef}
        onInputChange={handleInputChange}
        onSubmit={handleSubmit}
      />
      <ButtonGrid
        onDigit={(d) => applyTransform((s) => T.insertNumberChar(s, d))}
        onDot={() => applyTransform((s) => T.insertNumberChar(s, "."))}
        onOperator={(op) => applyTransform((s) => T.insertText(s, op))}
        onPercent={() => applyTransform((s) => T.insertText(s, "%"))}
        onFunc={(fn) => applyTransform((s) => T.insertFunction(s, fn))}
        onOpenParen={() => applyTransform((s) => T.insertOpenParen(s))}
        onCloseParen={() => applyTransform((s) => T.closeParen(s))}
        onBackspace={() => applyTransform((s) => T.backspace(s))}
        onClear={handleClear}
        onSubmit={handleSubmit}
      />
      <History
        entries={history}
        onSelect={handleSelectHistory}
        onClear={handleClearHistory}
      />
    </div>
  );
}
