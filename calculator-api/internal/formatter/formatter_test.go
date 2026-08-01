package formatter

import (
	"math"
	"testing"
)

func TestFormatIntegers(t *testing.T) {
	cases := map[float64]string{
		0:    "0",
		42:   "42",
		512:  "512",
		210:  "210",
		-7:   "-7",
		1000: "1000",
	}
	for f, want := range cases {
		if got := Format(f); got != want {
			t.Errorf("Format(%v) = %q, want %q", f, got, want)
		}
	}
}

func TestFormatStripsFloatNoise(t *testing.T) {
	if got := Format(0.1 + 0.2); got != "0.3" {
		t.Errorf("Format(0.1+0.2) = %q, want \"0.3\"", got)
	}
	if got := Format(0.1 + 0.2 + 0.3); got != "0.6" {
		t.Errorf("Format(0.1+0.2+0.3) = %q, want \"0.6\"", got)
	}
}

func TestFormatDecimals(t *testing.T) {
	cases := map[float64]string{
		3.14:  "3.14",
		0.05:  "0.05",
		13.9:  "13.9",
		203.7: "203.7",
		0.125: "0.125",
	}
	for f, want := range cases {
		if got := Format(f); got != want {
			t.Errorf("Format(%v) = %q, want %q", f, got, want)
		}
	}
}

func TestFormatIrrational(t *testing.T) {
	got := Format(1.4142135623730951)
	if got != "1.41421356237" {
		t.Errorf("Format(sqrt2) = %q, want \"1.41421356237\"", got)
	}
}

func TestFormatNegative(t *testing.T) {
	if got := Format(-2.5); got != "-2.5" {
		t.Errorf("Format(-2.5) = %q, want \"-2.5\"", got)
	}
}

func TestFormatSpecialValues(t *testing.T) {
	cases := map[float64]string{
		math.NaN():   "NaN",
		math.Inf(1):  "Infinity",
		math.Inf(-1): "-Infinity",
	}
	for f, want := range cases {
		if got := Format(f); got != want {
			t.Errorf("Format(%v) = %q, want %q", f, got, want)
		}
	}
}

func TestFormatLargeInteger(t *testing.T) {
	if got := Format(1e6); got != "1000000" {
		t.Errorf("Format(1e6) = %q, want \"1000000\"", got)
	}
	if got := Format(1e20); got == "" {
		t.Error("expected non-empty result for very large number")
	}
}

func TestFormatVerySmall(t *testing.T) {
	if got := Format(0.001); got != "0.001" {
		t.Errorf("Format(0.001) = %q, want \"0.001\"", got)
	}
}
