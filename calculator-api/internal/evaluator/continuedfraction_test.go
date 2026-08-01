package evaluator

import "testing"

func TestRecoverRationalSimple(t *testing.T) {
	cases := []struct {
		f        float64
		num, den int
	}{
		{1.0 / 3.0, 1, 3},
		{2.0 / 3.0, 2, 3},
		{1.0 / 2.0, 1, 2},
		{3.0 / 4.0, 3, 4},
		{1.0 / 5.0, 1, 5},
		{0.5, 1, 2},
		{0.25, 1, 4},
		{2.5, 5, 2},
		{0.0, 0, 1},
		{1.0, 1, 1},
	}
	for _, c := range cases {
		num, den, ok := RecoverRational(c.f)
		if !ok {
			t.Fatalf("RecoverRational(%v): expected ok, got false", c.f)
		}
		if num != c.num || den != c.den {
			t.Fatalf("RecoverRational(%v): expected %d/%d, got %d/%d", c.f, c.num, c.den, num, den)
		}
	}
}

func TestRecoverRationalNegative(t *testing.T) {
	num, den, ok := RecoverRational(-1.0 / 3.0)
	if !ok {
		t.Fatal("expected ok for -1/3")
	}
	if num != -1 || den != 3 {
		t.Fatalf("expected -1/3, got %d/%d", num, den)
	}
}

func TestRecoverRationalIrrationalRejected(t *testing.T) {
	irrationals := []float64{
		1.4142135623730951, // sqrt(2)
		3.141592653589793,  // pi
		2.718281828459045,  // e
	}
	for _, f := range irrationals {
		if _, _, ok := RecoverRational(f); ok {
			t.Fatalf("RecoverRational(%v): expected rejection for irrational, got ok", f)
		}
	}
}

func TestRecoverRationalHighDenominatorRejected(t *testing.T) {
	// 0.3333 = 3333/10000, denominator beyond maxDen -> rejected
	if _, _, ok := RecoverRational(0.3333); ok {
		t.Fatal("expected rejection for 0.3333 (den > 1000)")
	}
}

func TestRecoverRationalSpecialValues(t *testing.T) {
	if _, _, ok := RecoverRational(0); !ok {
		t.Fatal("expected ok for 0")
	}
}
