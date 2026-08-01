package formatter

import (
	"math"
	"strconv"
)

// Format converts a float64 result into a clean display string.
//
// The evaluator runs in float64, so noise like 0.1+0.2 = 0.30000000000000004
// can appear. Format strips that noise by:
//   - rendering integers in a reasonable range without decimals or scientific
//     notation (512 -> "512", 210 -> "210");
//   - rendering everything else to 12 significant figures with 'g', which
//     rounds away float noise while preserving meaningful precision for
//     irrationals (sqrt(2) -> "1.41421356237").
func Format(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return strconv.FormatFloat(f, 'f', 0, 64)
	}
	return strconv.FormatFloat(f, 'g', 12, 64)
}
