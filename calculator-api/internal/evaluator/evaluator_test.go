package evaluator

import (
	"testing"

	"calculator-api/internal/parser"
)

// evalStr parses and evaluates an expression, returning the result or error.
func evalStr(t *testing.T, src string) (float64, error) {
	t.Helper()
	node, err := parser.Parse(src)
	if err != nil {
		return 0, err
	}
	return Evaluate(node, Degrees)
}

// evalStrMode parses and evaluates an expression in the given angle mode.
func evalStrMode(t *testing.T, src string, mode AngleMode) (float64, error) {
	t.Helper()
	node, err := parser.Parse(src)
	if err != nil {
		return 0, err
	}
	return Evaluate(node, mode)
}

func mustEvalMode(t *testing.T, src string, mode AngleMode) float64 {
	t.Helper()
	v, err := evalStrMode(t, src, mode)
	if err != nil {
		t.Fatalf("Evaluate(%q, %s): unexpected error %v", src, mode, err)
	}
	return v
}

func mustEval(t *testing.T, src string) float64 {
	t.Helper()
	v, err := evalStr(t, src)
	if err != nil {
		t.Fatalf("Evaluate(%q): unexpected error %v", src, err)
	}
	return v
}

func TestBasicArithmetic(t *testing.T) {
	cases := map[string]float64{
		"2 + 3":     5,
		"10 - 4":    6,
		"6 * 7":     42,
		"20 / 4":    5,
		"2 + 3 * 4": 14,
		"(2 + 3) * 4": 20,
	}
	for src, want := range cases {
		if got := mustEval(t, src); got != want {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestPower(t *testing.T) {
	cases := map[string]float64{
		"2^3":   8,
		"2^3^2": 512, // right-assoc: 2^(3^2) = 2^9
		"2^-3":  0.125,
		"-2^2":  -4, // unary minus looser than ^
		"(-2)^2": 4,
		"4^0.5": 2,
	}
	for src, want := range cases {
		if got := mustEval(t, src); got != want {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestPercentFraction(t *testing.T) {
	cases := map[string]float64{
		"5%":       0.05,
		"200 * 5%": 10, // 200 * 0.05
		"200 / 5%": 4000,
	}
	for src, want := range cases {
		if got := mustEval(t, src); got != want {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestPercentRelative(t *testing.T) {
	cases := map[string]float64{
		"200 + 5%":      210,  // 200 + (200 * 0.05)
		"200 - 5%":      190,  // 200 - (200 * 0.05)
		"200 + 5% + 3":  213,  // running value 210 + 3
		"200 + 5% - 3%": 203.7, // 210 - (210 * 0.03)
	}
	for src, want := range cases {
		if got := mustEval(t, src); got != want {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestPercentParensReset(t *testing.T) {
	// (200 + 5)% = 205% = 2.05 (no % inside parens)
	if got := mustEval(t, "(200 + 5)%"); got != 2.05 {
		t.Errorf("(200 + 5)%% = %v, want 2.05", got)
	}
}

func TestSqrt(t *testing.T) {
	cases := map[string]float64{
		"sqrt(16)":  4,
		"sqrt(0)":   0,
		"sqrt(2)":   1.4142135623730951,
	}
	for src, want := range cases {
		if got := mustEval(t, src); got != want {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestTrigFuncs(t *testing.T) {
	cases := map[string]float64{
		"sin(0)":   0,
		"cos(0)":   1,
		"tan(0)":    0,
		"sin(30)":  0.5, // 30° = π/6
		"cos(60)":  0.5, // 60° = π/3
		"tan(45)":  1,   // 45° = π/4
		"sin(90)":  1,   // 90° = π/2
		"cos(180)": -1,  // 180° = π
		"sen(30)":  0.5, // Portuguese alias, same result
	}
	for src, want := range cases {
		got := mustEval(t, src)
		if !approxEqual(got, want, 1e-9) {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestTrigFuncsRadians(t *testing.T) {
	// In radians mode the argument is used directly. Trivial anchors first
	// (sin(0)=0, cos(0)=1, tan(0)=0), then values that diverge from the
	// degrees-mode results.
	cases := map[string]float64{
		"sin(0)":             0,
		"cos(0)":             1,
		"tan(0)":             0,
		"sin(1.57079632679)": 1, // ≈ π/2
		"cos(3.14159265359)": -1, // ≈ π
		"tan(0.78539816339)": 1, // ≈ π/4
	}
	for src, want := range cases {
		got := mustEvalMode(t, src, Radians)
		if !approxEqual(got, want, 1e-9) {
			t.Errorf("rad %q = %v, want %v", src, got, want)
		}
	}

	// The same input must produce a different result across modes: sin(30)
	// is 0.5 in degrees but ~-0.988 in radians.
	degVal := mustEval(t, "sin(30)")
	radVal := mustEvalMode(t, "sin(30)", Radians)
	if approxEqual(degVal, radVal, 1e-9) {
		t.Errorf("sin(30) should differ by mode: deg=%v rad=%v", degVal, radVal)
	}
	if !approxEqual(degVal, 0.5, 1e-9) {
		t.Errorf("deg sin(30) = %v, want 0.5", degVal)
	}
}

func TestLogFuncs(t *testing.T) {
	cases := map[string]float64{
		"log(10)":   1,
		"log(100)":  2,
		"log(1)":    0,
		"log(1000)": 3,
		"ln(1)":     0,
		"ln(2.718281828459045)": 1, // ln(e)
		"ln(10)":    2.302585092994046,
	}
	for src, want := range cases {
		got := mustEval(t, src)
		if !approxEqual(got, want, 1e-9) {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestSignAwarePower(t *testing.T) {
	// Results are float64; math.Pow introduces tiny noise for rational roots,
	// which the formatter strips at display time. Compare with tolerance here.
	cases := map[string]float64{
		"(-8)^(1/3)":     -2, // odd denominator -> real cube root
		"(-8)^(2/3)":     4,  // odd denom, even numerator -> positive
		"(-8)^(1/3) + 2": 0,
	}
	for src, want := range cases {
		got := mustEval(t, src)
		if !approxEqual(got, want, 1e-9) {
			t.Errorf("%q = %v, want %v", src, got, want)
		}
	}
}

func TestDomainErrors(t *testing.T) {
	cases := []struct {
		src     string
		wantMsg string
	}{
		{"1 / 0", "division by zero"},
		{"sqrt(-1)", "square root"},
		{"log(-1)", "logarithm"},
		{"log(0)", "logarithm"},
		{"ln(-5)", "logarithm"},
		{"ln(0)", "logarithm"},
		{"0^0", "0^0 is undefined"},
		{"0^-1", "division by zero"},
		{"(-2)^0.5", "even root"},
		{"(-8)^sqrt(2)", "irrational"},
	}
	for _, c := range cases {
		_, err := evalStr(t, c.src)
		if err == nil {
			t.Errorf("%q: expected domain error, got nil", c.src)
			continue
		}
		de, ok := err.(*DomainError)
		if !ok {
			t.Errorf("%q: expected *DomainError, got %T", c.src, err)
			continue
		}
		if !contains(de.Message, c.wantMsg) {
			t.Errorf("%q: error %q does not contain %q", c.src, de.Message, c.wantMsg)
		}
	}
}

func TestUnaryMinus(t *testing.T) {
	if got := mustEval(t, "--2"); got != 2 {
		t.Errorf("--2 = %v, want 2", got)
	}
	if got := mustEval(t, "2 * -3"); got != -6 {
		t.Errorf("2 * -3 = %v, want -6", got)
	}
}

func approxEqual(a, b, tol float64) bool {
	if a == b {
		return true
	}
	return (a-b) < tol && (b-a) < tol
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || (len(sub) > 0 && indexOf(s, sub) >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
