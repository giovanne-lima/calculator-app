// Button transform logic: pure functions over a cursor state.
//
// Buttons apply transforms (auto-insert *, auto-close parens, ) no-op when
// unbalanced). Keyboard input passes through raw — the backend's
// discriminated error contract catches any invalid expression.
//
// Implicit-multiplication rule:
//   - A number char (digit or ".") only auto-multiplies after a CLOSED value
//     (")" or "%"), because adjacent digits form a multi-digit number, e.g.
//     "2" then "3" -> "23", not "2*3". But ")5" -> ")*5".
//   - "(" and function names auto-multiply after ANY value-end (digit, ".",
//     ")", "%"), e.g. "2(" -> "2*(", ")(" -> ")*(".

export interface CursorState {
  value: string;
  start: number;
  end: number;
}

// A definitely-closed value: a ")" or "%". A digit is NOT closed because the
// next digit continues the same number.
function isClosedValue(ch: string | undefined): boolean {
  if (!ch) return false;
  return ch === ")" || ch === "%";
}

// Any character that ends (or can end) a value: digit, ".", ")", "%".
function isValueEnd(ch: string | undefined): boolean {
  if (!ch) return false;
  return /[0-9.)%]/.test(ch);
}

export function countUnmatchedParens(value: string): number {
  let depth = 0;
  for (const ch of value) {
    if (ch === "(") depth++;
    else if (ch === ")") depth--;
  }
  return depth;
}

// Insert raw text at the current selection, replacing it. Cursor ends after.
export function insertText(state: CursorState, text: string): CursorState {
  const before = state.value.slice(0, state.start);
  const after = state.value.slice(state.end);
  const value = before + text + after;
  const cursor = before.length + text.length;
  return { value, start: cursor, end: cursor };
}

// Insert a number character (digit or "."). Auto-multiplies only after a
// closed value (")" or "%"), so "2"+"3" = "23" but ")5" = ")*5".
export function insertNumberChar(state: CursorState, ch: string): CursorState {
  const prev = state.start > 0 ? state.value[state.start - 1] : undefined;
  if (isClosedValue(prev)) {
    return insertText(state, "*" + ch);
  }
  return insertText(state, ch);
}

// Insert "(" with auto-multiply after any value-end.
export function insertOpenParen(state: CursorState): CursorState {
  const prev = state.start > 0 ? state.value[state.start - 1] : undefined;
  if (isValueEnd(prev)) {
    return insertText(state, "*(");
  }
  return insertText(state, "(");
}

// Insert a function (e.g. sqrt) with auto-close: inserts "sqrt()" and places
// the cursor between the parentheses. Auto-multiply after any value-end.
export function insertFunction(state: CursorState, fnName: string): CursorState {
  const prev = state.start > 0 ? state.value[state.start - 1] : undefined;
  const prefix = isValueEnd(prev) ? "*" : "";
  const before = state.value.slice(0, state.start);
  const after = state.value.slice(state.end);
  const value = before + prefix + fnName + "()" + after;
  const cursor = before.length + prefix.length + fnName.length + 1;
  return { value, start: cursor, end: cursor };
}

// Close a parenthesis: a no-op when there is no unmatched "(" to close.
export function closeParen(state: CursorState): CursorState {
  if (countUnmatchedParens(state.value) <= 0) {
    return state;
  }
  return insertText(state, ")");
}

// Recognized function names — must match the backend tokenizer's isFuncName.
const FUNC_NAMES = ["sqrt", "log", "ln", "sin", "cos", "tan", "sen", "tg"];

export function backspace(state: CursorState): CursorState {
  if (state.start !== state.end) {
    return insertText(state, "");
  }
  if (state.start === 0) return state;

  // Smart delete: inside an empty function call like "sin(|)", remove the
  // entire function name + parentheses in one keystroke instead of leaving
  // a dangling ")".
  if (state.value[state.start - 1] === "(" && state.value[state.start] === ")") {
    const before = state.value.slice(0, state.start);
    for (const fn of FUNC_NAMES) {
      if (before.endsWith(fn + "(")) {
        const cutStart = state.start - fn.length - 1;
        const value = state.value.slice(0, cutStart) + state.value.slice(state.start + 1);
        return { value, start: cutStart, end: cutStart };
      }
    }
  }

  const value = state.value.slice(0, state.start - 1) + state.value.slice(state.start);
  const cursor = state.start - 1;
  return { value, start: cursor, end: cursor };
}

export function clear(): CursorState {
  return { value: "", start: 0, end: 0 };
}

// Build a cursor state from a live input element.
export function fromInput(el: HTMLInputElement): CursorState {
  return {
    value: el.value,
    start: el.selectionStart ?? el.value.length,
    end: el.selectionEnd ?? el.value.length,
  };
}
