import type { RefObject } from "react";
import type { ErrorType } from "../lib/types";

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
  inputRef: RefObject<HTMLInputElement>;
  onInputChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onSubmit: () => void;
}

export function Display({
  expression,
  result,
  error,
  loading,
  inputRef,
  onInputChange,
  onSubmit,
}: DisplayProps) {
  return (
    <div className="display" onClick={() => inputRef.current?.focus()}>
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
