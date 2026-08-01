import type { RefObject } from "react";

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
    <div className="display">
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
        placeholder="Enter an expression…"
        spellCheck={false}
        autoComplete="off"
        inputMode="text"
      />
      {error && (
        <div className="error-line">
          <span className="error-type">{error.type} error</span>: {error.message}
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
