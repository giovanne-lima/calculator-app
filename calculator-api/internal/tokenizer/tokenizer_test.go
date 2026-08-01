package tokenizer

import (
	"testing"
)

func TestTokenizeNumbers(t *testing.T) {
	cases := []struct {
		src    string
		value  float64
	}{
		{"0", 0},
		{"42", 42},
		{"3.14", 3.14},
		{".5", 0.5},
		{"1.", 1.0},
		{"100.25", 100.25},
	}
	for _, c := range cases {
		toks, err := Tokenize(c.src)
		if err != nil {
			t.Fatalf("%q: unexpected error %v", c.src, err)
		}
		if len(toks) != 2 || toks[0].Type != TokNumber {
			t.Fatalf("%q: expected one number token, got %v", c.src, toks)
		}
		if toks[0].Value != c.value {
			t.Fatalf("%q: expected %v, got %v", c.src, c.value, toks[0].Value)
		}
	}
}

func TestTokenizeOperators(t *testing.T) {
	src := "+-*/^%()"
	toks, err := Tokenize(src)
	if err != nil {
		t.Fatal(err)
	}
	expected := []TokenType{TokPlus, TokMinus, TokStar, TokSlash, TokCaret, TokPercent, TokLParen, TokRParen, TokEOF}
	if len(toks) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(toks), toks)
	}
	for i, et := range expected {
		if toks[i].Type != et {
			t.Fatalf("token %d: expected %v, got %v", i, et, toks[i].Type)
		}
	}
}

func TestTokenizeFunc(t *testing.T) {
	for _, name := range []string{"sqrt", "log", "ln", "sen", "sin", "cos", "tg", "tan"} {
		toks, err := Tokenize(name)
		if err != nil {
			t.Fatalf("%q: unexpected error %v", name, err)
		}
		if toks[0].Type != TokFunc {
			t.Fatalf("%q: expected TokFunc, got %v", name, toks[0])
		}
		if toks[0].Text != name {
			t.Fatalf("%q: expected Text %q, got %q", name, name, toks[0].Text)
		}
	}
}

func TestTokenizePositions(t *testing.T) {
	toks, err := Tokenize("2 + 3")
	if err != nil {
		t.Fatal(err)
	}
	if toks[0].Pos != 0 {
		t.Fatalf("expected pos 0, got %d", toks[0].Pos)
	}
	if toks[1].Pos != 2 {
		t.Fatalf("expected pos 2, got %d", toks[1].Pos)
	}
	if toks[2].Pos != 4 {
		t.Fatalf("expected pos 4, got %d", toks[2].Pos)
	}
}

func TestTokenizeUnknownIdentifier(t *testing.T) {
	_, err := Tokenize("foo(1)")
	if err == nil {
		t.Fatal("expected error for unknown identifier")
	}
	se, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("expected *SyntaxError, got %T", err)
	}
	if se.Pos != 0 {
		t.Fatalf("expected pos 0, got %d", se.Pos)
	}
}

func TestTokenizeUnexpectedChar(t *testing.T) {
	_, err := Tokenize("2 @ 3")
	if err == nil {
		t.Fatal("expected error for unexpected character")
	}
	se, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("expected *SyntaxError, got %T", err)
	}
	if se.Pos != 2 {
		t.Fatalf("expected pos 2, got %d", se.Pos)
	}
}

func TestTokenizeEmpty(t *testing.T) {
	toks, err := Tokenize("")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 1 || toks[0].Type != TokEOF {
		t.Fatalf("expected single EOF token, got %v", toks)
	}
}

func TestTokenizeWhitespaceSkipped(t *testing.T) {
	toks, err := Tokenize("  2\t+\n3  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != 4 {
		t.Fatalf("expected 4 tokens, got %d", len(toks))
	}
	if toks[0].Value != 2 || toks[1].Type != TokPlus || toks[2].Value != 3 {
		t.Fatalf("unexpected tokens: %v", toks)
	}
}
