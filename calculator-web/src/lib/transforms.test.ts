import { describe, it, expect } from "vitest";
import {
  insertNumberChar,
  insertOpenParen,
  insertFunction,
  insertText,
  closeParen,
  backspace,
  countUnmatchedParens,
  clear,
  fromInput,
} from "./transforms";

interface State {
  value: string;
  start: number;
  end: number;
}

const st = (value: string, start?: number, end?: number): State => ({
  value,
  start: start ?? value.length,
  end: end ?? value.length,
});

describe("insertNumberChar — digits/dot", () => {
  it("continues a number (no multiply): 2 then 3 -> 23", () => {
    expect(insertNumberChar(st("2"), "3")).toEqual(st("23"));
  });

  it("auto-multiplies after a close paren: )5 -> )*5", () => {
    expect(insertNumberChar(st("2)"), "5")).toEqual(st("2)*5"));
  });

  it("auto-multiplies after %: 5% then 3 -> 5%*3", () => {
    expect(insertNumberChar(st("5%"), "3")).toEqual(st("5%*3"));
  });

  it("does not multiply after an operator", () => {
    expect(insertNumberChar(st("2+"), "3")).toEqual(st("2+3"));
  });

  it("inserts at the start with no multiply", () => {
    expect(insertNumberChar(st(""), "5")).toEqual(st("5"));
  });

  it("appends a dot to a number without multiply", () => {
    expect(insertNumberChar(st("2"), ".")).toEqual(st("2."));
  });
});

describe("insertOpenParen", () => {
  it("auto-multiplies after a number: 2( -> 2*(", () => {
    expect(insertOpenParen(st("2"))).toEqual(st("2*(", 3, 3));
  });

  it("auto-multiplies after ): )5( ... )(", () => {
    expect(insertOpenParen(st("(2+3)"))).toEqual(st("(2+3)*(", 7, 7));
  });

  it("auto-multiplies after %: 5%( -> 5%*(", () => {
    expect(insertOpenParen(st("5%"))).toEqual(st("5%*(", 4, 4));
  });

  it("does not multiply after an operator", () => {
    expect(insertOpenParen(st("2+"))).toEqual(st("2+("));
  });

  it("does not multiply at the start", () => {
    expect(insertOpenParen(st(""))).toEqual(st("("));
  });
});

describe("insertFunction — auto close", () => {
  it("inserts sqrt() with the cursor inside", () => {
    expect(insertFunction(st(""), "sqrt")).toEqual(st("sqrt()", 5, 5));
  });

  it("auto-inserts * before sqrt after a number", () => {
    expect(insertFunction(st("2"), "sqrt")).toEqual(st("2*sqrt()", 7, 7));
  });

  it("does not multiply after an operator", () => {
    expect(insertFunction(st("2+"), "sqrt")).toEqual(st("2+sqrt()", 7, 7));
  });
});

describe("insertText", () => {
  it("inserts an operator raw", () => {
    expect(insertText(st("2"), "+")).toEqual(st("2+"));
  });
});

describe("closeParen", () => {
  it("inserts ) when an unmatched paren exists", () => {
    expect(closeParen(st("(2+3"))).toEqual(st("(2+3)", 5, 5));
  });

  it("is a no-op when there is no unmatched paren", () => {
    const s = st("(2+3)");
    expect(closeParen(s)).toEqual(s);
  });

  it("is a no-op on empty input", () => {
    const s = st("");
    expect(closeParen(s)).toEqual(s);
  });
});

describe("backspace", () => {
  it("deletes the char before the cursor", () => {
    expect(backspace(st("2+3"))).toEqual(st("2+", 2, 2));
  });

  it("is a no-op at the start", () => {
    const s = st("abc", 0, 0);
    expect(backspace(s)).toEqual(s);
  });

  it("deletes a selection", () => {
    expect(backspace(st("hello", 1, 4))).toEqual(st("ho", 1, 1));
  });

  it("deletes an empty function call in one keystroke: sin(|) -> empty", () => {
    // insertFunction places cursor between the parens: "sin(|)"
    expect(backspace(st("sin()", 4, 4))).toEqual(st("", 0, 0));
  });

  it("deletes an empty sqrt call: sqrt(|) -> empty", () => {
    expect(backspace(st("sqrt()", 5, 5))).toEqual(st("", 0, 0));
  });

  it("deletes a function call leaving the operator: 5*sin(|) -> 5*", () => {
    expect(backspace(st("5*sin()", 6, 6))).toEqual(st("5*", 2, 2));
  });

  it("does not collapse when the function has content: sin(5|) -> sin(|)", () => {
    // After deleting the 5, cursor lands at sin(|); next backspace collapses.
    expect(backspace(st("sin(5)", 5, 5))).toEqual(st("sin()", 4, 4));
  });
});

describe("countUnmatchedParens", () => {
  it("counts unmatched parens", () => {
    expect(countUnmatchedParens("(2+3")).toBe(1);
    expect(countUnmatchedParens("(2+3)")).toBe(0);
    expect(countUnmatchedParens("((2)")).toBe(1);
    expect(countUnmatchedParens("")).toBe(0);
  });
});

describe("clear", () => {
  it("resets to an empty state", () => {
    expect(clear()).toEqual({ value: "", start: 0, end: 0 });
  });
});

describe("fromInput", () => {
  it("reads value and selection from a live input element", () => {
    const el = document.createElement("input");
    el.value = "2+3";
    el.selectionStart = 3;
    el.selectionEnd = 3;
    expect(fromInput(el)).toEqual({ value: "2+3", start: 3, end: 3 });
  });
});
