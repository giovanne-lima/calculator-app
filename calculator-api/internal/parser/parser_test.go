package parser

import (
	"strings"
	"testing"

	"calculator-api/internal/tokenizer"
)

func mustParse(t *testing.T, src string) Node {
	t.Helper()
	node, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse(%q): unexpected error %v", src, err)
	}
	return node
}

func TestPrecedence(t *testing.T) {
	// 2 + 3 * 4 = 14
	node := mustParse(t, "2 + 3 * 4")
	bn, ok := node.(*BinaryNode)
	if !ok || bn.Op != "+" {
		t.Fatalf("expected + at top, got %v", node)
	}
	right, ok := bn.Right.(*BinaryNode)
	if !ok || right.Op != "*" {
		t.Fatalf("expected * on the right, got %v", bn.Right)
	}
}

func TestPowerRightAssociative(t *testing.T) {
	// 2^3^2 = 2^(3^2)
	node := mustParse(t, "2^3^2")
	bn, ok := node.(*BinaryNode)
	if !ok || bn.Op != "^" {
		t.Fatalf("expected ^ at top, got %v", node)
	}
	inner, ok := bn.Right.(*BinaryNode)
	if !ok || inner.Op != "^" {
		t.Fatalf("expected ^ as right child, got %v", bn.Right)
	}
}

func TestUnaryMinusLooserThanPower(t *testing.T) {
	// -2^2 = -(2^2)
	node := mustParse(t, "-2^2")
	un, ok := node.(*UnaryMinusNode)
	if !ok {
		t.Fatalf("expected UnaryMinusNode at top, got %T", node)
	}
	pw, ok := un.Operand.(*BinaryNode)
	if !ok || pw.Op != "^" {
		t.Fatalf("expected ^ inside unary minus, got %v", un.Operand)
	}
}

func TestPowerAcceptsUnaryExponent(t *testing.T) {
	// 2^-3 parses as 2^(-3)
	node := mustParse(t, "2^-3")
	bn, ok := node.(*BinaryNode)
	if !ok || bn.Op != "^" {
		t.Fatalf("expected ^ at top, got %v", node)
	}
	if _, ok := bn.Right.(*UnaryMinusNode); !ok {
		t.Fatalf("expected unary minus as exponent, got %v", bn.Right)
	}
}

func TestPercentIsPostfix(t *testing.T) {
	// 5% -> PercentNode(5)
	node := mustParse(t, "5%")
	pn, ok := node.(*PercentNode)
	if !ok {
		t.Fatalf("expected PercentNode at top, got %T", node)
	}
	if _, ok := pn.Operand.(*NumberNode); !ok {
		t.Fatalf("expected NumberNode inside percent, got %v", pn.Operand)
	}
}

func TestPercentAsRightOfPlus(t *testing.T) {
	// 200 + 5% -> Binary(+, 200, Percent(5))
	node := mustParse(t, "200 + 5%")
	bn, ok := node.(*BinaryNode)
	if !ok || bn.Op != "+" {
		t.Fatalf("expected + at top, got %v", node)
	}
	if _, ok := bn.Right.(*PercentNode); !ok {
		t.Fatalf("expected PercentNode as right of +, got %v", bn.Right)
	}
}

func TestParens(t *testing.T) {
	// (2 + 3) * 4
	node := mustParse(t, "(2 + 3) * 4")
	bn, ok := node.(*BinaryNode)
	if !ok || bn.Op != "*" {
		t.Fatalf("expected * at top, got %v", node)
	}
	if _, ok := bn.Left.(*BinaryNode); !ok {
		t.Fatalf("expected parenthesized expression as left, got %v", bn.Left)
	}
}

func TestFuncNode(t *testing.T) {
	node := mustParse(t, "sqrt(16)")
	fn, ok := node.(*FuncNode)
	if !ok {
		t.Fatalf("expected FuncNode, got %T", node)
	}
	if fn.Name != "sqrt" {
		t.Fatalf("expected name sqrt, got %q", fn.Name)
	}
	if _, ok := fn.Arg.(*NumberNode); !ok {
		t.Fatalf("expected NumberNode as arg, got %v", fn.Arg)
	}
}

func TestChainedOperatorsLeftAssoc(t *testing.T) {
	// 200 + 5% + 3 -> ((200 + 5%) + 3)
	node := mustParse(t, "200 + 5% + 3")
	bn, ok := node.(*BinaryNode)
	if !ok || bn.Op != "+" {
		t.Fatalf("expected + at top, got %v", node)
	}
	left, ok := bn.Left.(*BinaryNode)
	if !ok || left.Op != "+" {
		t.Fatalf("expected + as left child, got %v", bn.Left)
	}
}

func TestSyntaxErrorPosition(t *testing.T) {
	_, err := Parse("2 + + 3")
	if err == nil {
		t.Fatal("expected syntax error")
	}
	se, ok := err.(*tokenizer.SyntaxError)
	if !ok {
		t.Fatalf("expected *SyntaxError, got %T", err)
	}
	if se.Pos != 4 {
		t.Fatalf("expected pos 4, got %d", se.Pos)
	}
}

func TestSyntaxErrorUnclosedParen(t *testing.T) {
	_, err := Parse("(2 + 3")
	if err == nil {
		t.Fatal("expected syntax error for unclosed paren")
	}
}

func TestSyntaxErrorExtraTokens(t *testing.T) {
	_, err := Parse("2 3")
	if err == nil {
		t.Fatal("expected syntax error for extra tokens")
	}
}

func TestSyntaxErrorEmpty(t *testing.T) {
	_, err := Parse("")
	if err == nil {
		t.Fatal("expected syntax error for empty expression")
	}
}

func TestParseRejectsDeepNesting(t *testing.T) {
	// Well under the limit parses fine.
	if _, err := Parse(strings.Repeat("(", 50) + "1" + strings.Repeat(")", 50)); err != nil {
		t.Fatalf("50 levels should parse, got: %v", err)
	}

	// Far over the limit is rejected as a syntax error, without recursing.
	expr := strings.Repeat("(", 10000) + "1" + strings.Repeat(")", 10000)
	_, err := Parse(expr)
	if err == nil {
		t.Fatal("expected syntax error for deeply nested expression")
	}
	se, ok := err.(*tokenizer.SyntaxError)
	if !ok {
		t.Fatalf("expected *SyntaxError, got %T", err)
	}
	if !strings.Contains(se.Message, "depth") {
		t.Errorf("expected depth-related message, got %q", se.Message)
	}
}

func TestParseRejectsDeepFunc(t *testing.T) {
	// Nested function calls also trip the depth guard.
	expr := strings.Repeat("sqrt(", 10000) + "1" + strings.Repeat(")", 10000)
	_, err := Parse(expr)
	if err == nil {
		t.Fatal("expected syntax error for deeply nested sqrt")
	}
}
