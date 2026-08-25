package plasma

import (
	"fmt"
	"math"
	"strconv"
)

func Sci(v float64, digits int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Sprintf("%g", v)
	}
	return strconv.FormatFloat(v, 'e', digits, 64)
}

func SciShort(v float64) string {
	return Sci(v, 4)
}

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

func fmtKey(te, ne float64, z int) string {
	return fmt.Sprintf("te=%.6g|ne=%.6g|z=%d", te, ne, z)
}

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
