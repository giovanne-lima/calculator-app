interface ButtonGridProps {
  onDigit: (d: string) => void;
  onDot: () => void;
  onOperator: (op: string) => void;
  onPercent: () => void;
  onFunc: (fn: string) => void;
  onOpenParen: () => void;
  onCloseParen: () => void;
  onBackspace: () => void;
  onClear: () => void;
  onSubmit: () => void;
}

export function ButtonGrid(props: ButtonGridProps) {
  return (
    <div className="grid">
      <button className="fn" onClick={() => props.onFunc("sin")}>sin</button>
      <button className="fn" onClick={() => props.onFunc("cos")}>cos</button>
      <button className="fn" onClick={() => props.onFunc("tan")}>tan</button>
      <button className="fn" onClick={() => props.onFunc("log")}>log</button>

      <button className="fn" onClick={() => props.onFunc("ln")}>ln</button>
      <button className="fn" onClick={() => props.onFunc("sqrt")}>√</button>
      <button className="op" onClick={() => props.onOperator("^")}>xʸ</button>
      <button className="op" onClick={props.onPercent}>%</button>

      <button className="wide" onClick={props.onClear}>C</button>
      <button className="op" onClick={props.onOpenParen}>(</button>
      <button className="op" onClick={props.onCloseParen}>)</button>
      <button className="op" onClick={props.onBackspace}>⌫</button>

      <button onClick={() => props.onDigit("7")}>7</button>
      <button onClick={() => props.onDigit("8")}>8</button>
      <button onClick={() => props.onDigit("9")}>9</button>
      <button className="op" onClick={() => props.onOperator("/")}>÷</button>

      <button onClick={() => props.onDigit("4")}>4</button>
      <button onClick={() => props.onDigit("5")}>5</button>
      <button onClick={() => props.onDigit("6")}>6</button>
      <button className="op" onClick={() => props.onOperator("*")}>×</button>

      <button onClick={() => props.onDigit("1")}>1</button>
      <button onClick={() => props.onDigit("2")}>2</button>
      <button onClick={() => props.onDigit("3")}>3</button>
      <button className="op" onClick={() => props.onOperator("-")}>−</button>

      <button onClick={() => props.onDigit("0")}>0</button>
      <button onClick={props.onDot}>.</button>
      <button className="op" onClick={() => props.onOperator("+")}>+</button>
      <button className="accent equal" onClick={props.onSubmit}>=</button>
    </div>
  );
}
