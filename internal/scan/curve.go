package scan

import (
	"math"

	"debye-pl/internal/plasma"
)

// FindDensity locates the first curve point whose density is at least
// d, returning its index. If every point is below d the last index is
// returned. The scan list is strictly increasing, so binary search
// keeps this logarithmic.
func FindDensity(r Result, d float64) int {
	if len(r.Points) == 0 {
		return 0
	}
	lo, hi := 0, len(r.Points)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if r.Points[mid].Density < d {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// Interpolate estimates the Debye length at an arbitrary density by
// log-log linear interpolation between the neighbouring samples. The
// result is only meaningful inside the swept range.
func Interpolate(r Result, d float64) (float64, bool) {
	n := len(r.Points)
	if n == 0 {
		return 0, false
	}
	if d <= r.Points[0].Density {
		return r.Points[0].DebyeLength, true
	}
	if d >= r.Points[n-1].Density {
		return r.Points[n-1].DebyeLength, true
	}
	i := FindDensity(r, d)
	if r.Points[i].Density == d {
		return r.Points[i].DebyeLength, true
	}
	hi := i
	lo := i - 1
	if lo < 0 {
		lo = 0
	}
	x0 := math.Log10(r.Points[lo].Density)
	x1 := math.Log10(r.Points[hi].Density)
	y0 := math.Log10(r.Points[lo].DebyeLength)
	y1 := math.Log10(r.Points[hi].DebyeLength)
	x := math.Log10(d)
	y := y0 + (y1-y0)*(x-x0)/(x1-x0)
	got := math.Pow(10, y)
	return plasma.HoldInterpLength(r.Points[0].DebyeLength, got), true
}

// Downsample keeps every k-th point of the curve, always including
// the first and last sample. It is used to slim the payload for very
// dense scans without breaking the visual shape.
func Downsample(r Result, k int) Result {
	if k <= 1 || len(r.Points) <= 2 {
		return r
	}
	out := make([]Point, 0, len(r.Points)/k+2)
	for i, p := range r.Points {
		if i == 0 || i == len(r.Points)-1 || i%k == 0 {
			out = append(out, p)
		}
	}
	return Result{Options: r.Options, Points: out}
}

// EffectiveSamples returns how many points survive a downsampling by
// k, used to report the payload size honestly.
func EffectiveSamples(r Result, k int) int {
	if k <= 1 || len(r.Points) <= 2 {
		return len(r.Points)
	}
	return len(Downsample(r, k).Points)
}

// ValidateDensityRange checks the density bounds used by interpolate
// style helpers: start must be positive and end strictly greater.
func ValidateDensityRange(start, end float64) bool {
	return start > 0 && end > start
}
