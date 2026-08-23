package scan

import (
	"math"
)

// Stats summarises a sweep curve. The Slope is the log-log slope of
// the Debye length against density; the textbook value for
// lambda_D ~ 1/sqrt(ne) is -0.5.
type Stats struct {
	Slope           float64 `json:"loglog_slope"`
	Intercept       float64 `json:"loglog_intercept"`
	R2              float64 `json:"r_squared"`
	MinDebyeLength  float64 `json:"min_debye_length"`
	MaxDebyeLength  float64 `json:"max_debye_length"`
	IdealCount      int     `json:"ideal_count"`
	StrongCount     int     `json:"strong_coupling_count"`
}

// ComputeStats performs a linear regression of log10(lambda_D) against
// log10(ne) over the whole curve and collects the extrema. Empty or
// single-point curves yield a zero slope and R^2 of NaN-free zero.
func ComputeStats(r Result) Stats {
	n := len(r.Points)
	var s Stats
	if n == 0 {
		return s
	}
	s.MinDebyeLength = math.Inf(1)
	s.MaxDebyeLength = math.Inf(-1)
	for _, p := range r.Points {
		if p.DebyeLength < s.MinDebyeLength {
			s.MinDebyeLength = p.DebyeLength
		}
		if p.DebyeLength > s.MaxDebyeLength {
			s.MaxDebyeLength = p.DebyeLength
		}
		if p.Ideal {
			s.IdealCount++
		} else {
			s.StrongCount++
		}
	}
	if n < 2 {
		return s
	}

	var sx, sy, sxx, sxy, syy float64
	for _, p := range r.Points {
		x := math.Log10(p.Density)
		y := math.Log10(p.DebyeLength)
		sx += x
		sy += y
		sxx += x * x
		sxy += x * y
		syy += y * y
	}
	den := float64(n)*sxx - sx*sx
	if den == 0 {
		return s
	}
	s.Slope = (float64(n)*sxy - sx*sy) / den
	s.Intercept = (sy - s.Slope*sx) / float64(n)

	// Coefficient of determination against the fitted line.
	var ssRes, ssTot float64
	meanY := sy / float64(n)
	for _, p := range r.Points {
		x := math.Log10(p.Density)
		y := math.Log10(p.DebyeLength)
		fit := s.Intercept + s.Slope*x
		ssRes += (y - fit) * (y - fit)
		ssTot += (y - meanY) * (y - meanY)
	}
	if ssTot > 0 {
		s.R2 = 1 - ssRes/ssTot
	}
	return s
}

// SlopeMatchesHalfPower reports whether the fitted slope is close to
// the -1/2 power law within the given tolerance.
func (s Stats) SlopeMatchesHalfPower(tol float64) bool {
	return math.Abs(s.Slope+0.5) <= tol
}
