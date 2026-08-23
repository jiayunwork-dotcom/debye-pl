package plasma

import (
	"fmt"
	"math"
	"strconv"
)

// Sci renders a float in compact scientific notation with the given
// significant digits, e.g. Sci(9.765e-5, 4) == "9.765e-05". It is
// used by the CLI report and the scan summary so the numbers stay
// readable across many orders of magnitude.
func Sci(v float64, digits int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Sprintf("%g", v)
	}
	return strconv.FormatFloat(v, 'e', digits, 64)
}

// SciShort is Sci with four significant digits, the default.
func SciShort(v float64) string {
	return Sci(v, 4)
}

// FmtLike renders a value with the same precision as a reference
// value, which keeps paired columns aligned.
func FmtLike(ref, v float64) string {
	if ref == 0 {
		return fmt.Sprintf("%v", v)
	}
	mag := int(math.Floor(math.Log10(math.Abs(ref))))
	prec := 8
	if mag < -4 || mag > 6 {
		prec = 4
	}
	return fmt.Sprintf("%.*f", prec, v)
}

// fmtKey builds the deterministic key used by Input.Key.
func fmtKey(te, ne float64, z int) string {
	return fmt.Sprintf("te=%.6g|ne=%.6g|z=%d", te, ne, z)
}

// formatLength picks a human friendly unit for a length in metres and
// returns the scaled value with its unit name.
func formatLength(m float64) (float64, string) {
	switch {
	case m >= 1e-2:
		return m, "m"
	case m >= 1e-5:
		return m * 1e3, "mm"
	case m >= 1e-8:
		return m * 1e6, "um"
	default:
		return m * 1e9, "nm"
	}
}

// ScaleDensity returns a short label describing a density magnitude,
// used in scan axis labels.
func ScaleDensity(d float64) string {
	switch {
	case d >= 1e24:
		return "1e24+"
	case d >= 1e21:
		return "1e21"
	case d >= 1e18:
		return "1e18"
	case d >= 1e15:
		return "1e15"
	case d >= 1e12:
		return "1e12"
	case d >= 1e9:
		return "1e9"
	case d >= 1e6:
		return "1e6"
	default:
		return "1e3"
	}
}
