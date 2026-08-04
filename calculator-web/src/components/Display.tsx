import type { RefObject } from "react";
import type { ErrorType, AngleMode } from "../lib/types";

// Friendlier labels for each error category than the raw type string.
const ERROR_LABELS: Record<ErrorType, string> = {
  syntax: "Syntax error",
  domain: "Math error",
  internal: "Server error",
  network: "Connection error",
};

function errorLabel(type: string): string {
  return ERROR_LABELS[type as ErrorType] ?? `${type} error`;
}

interface DisplayProps {
  expression: string;
  result: string | null;
  error: { type: string; message: string; position?: number } | null;
  loading: boolean;
  angleMode: AngleMode;
  onToggleAngleMode: () => void;
  inputRef: RefObject<HTMLInputElement>;
  onInputChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onSubmit: () => void;
}

export function Display({
  expression,
  result,
  error,
  loading,
  angleMode,
  onToggleAngleMode,
  inputRef,
  onInputChange,
  onSubmit,
}: DisplayProps) {
  return (
    <div className="display" onClick={() => inputRef.current?.focus()}>
      <button
        type="button"
        className="angle-mode-badge"
        onClick={(e) => {
          e.stopPropagation();
          onToggleAngleMode();
        }}
        title={`Trig angles in ${
          angleMode === "deg" ? "degrees" : "radians"
        }. Click to switch.`}
        aria-label={`Switch angle mode, currently ${
          angleMode === "deg" ? "degrees" : "radians"
        }`}
      >
        {angleMode.toUpperCase()}
      </button>
      <input
        ref={inputRef}
        className="expression-input"
        type="text"
        value={expression}
        onChange={onInputChange}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            onSubmit();
          }
        }}

        spellCheck={false}
        autoComplete="off"
        inputMode="text"
      />
      {error && (
        <div className="error-line">
          <span className="error-type">{errorLabel(error.type)}</span>: {error.message}
          {error.position !== undefined && (
            <span className="error-position"> (at position {error.position})</span>
          )}
        </div>
      )}
      {!error && result !== null && <div className="result-line">= {result}</div>}
      {!error && loading && <div className="result-line">…</div>}
    </div>
  );
}
