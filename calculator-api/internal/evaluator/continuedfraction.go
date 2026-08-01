package evaluator

import "math"

// RecoverRational finds a rational approximation num/den (in lowest terms)
// to f using continued fractions.
//
// It returns ok=true only when some convergent with denominator <= maxDen
// approximates f within tolerance. Convergents are the best rational
// approximations for a given denominator bound, so if no convergent qualifies,
// no smaller-denominator fraction does either. This cleanly separates:
//   - rational exponents a user would type (1/3, 2/3, 1/2, ...) which recover
//     exactly within float64 precision;
//   - irrational exponents (sqrt(2), etc.) whose convergents never settle
//     within tolerance at a bounded denominator.
//
// The returned fraction is in lowest terms (a property of convergents).
func RecoverRational(f float64) (num, den int, ok bool) {
	const (
		tolerance = 1e-9
		maxDen    = 1000
		maxIter   = 64
	)

	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, 0, false
	}

	sign := 1
	x := f
	if x < 0 {
		sign = -1
		x = -x
	}

	// Convergent recurrence: h/k with h0,k0 and h1,k1 as previous two.
	h0, h1 := 0, 1
	k0, k1 := 1, 0

	for n := 0; n < maxIter; n++ {
		a := int(math.Floor(x))
		h := a*h1 + h0
		k := a*k1 + k0

		// Only accept matches within the bounded denominator range.
		if k > maxDen {
			break
		}
		if k > 0 {
			val := float64(h) / float64(k)
			if math.Abs(val-x) < tolerance {
				return sign * h, k, true
			}
		}

		h0, h1 = h1, h
		k0, k1 = k1, k

		frac := x - float64(a)
		if frac < 1e-15 {
			// Exact termination: f is a terminating continued fraction.
			return sign * h, k, true
		}
		x = 1.0 / frac
	}
	return 0, 0, false
}
