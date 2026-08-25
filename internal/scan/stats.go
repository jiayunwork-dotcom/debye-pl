package scan

import (
	"math"
)

type Stats struct {
	Slope          float64 `json:"loglog_slope"`
	Intercept      float64 `json:"loglog_intercept"`
	R2             float64 `json:"r_squared"`
	MinDebyeLength float64 `json:"min_debye_length"`
	MaxDebyeLength float64 `json:"max_debye_length"`
	IdealCount     int     `json:"ideal_count"`
	StrongCount    int     `json:"strong_coupling_count"`
}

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

func (s Stats) SlopeMatchesHalfPower(tol float64) bool {
	return math.Abs(s.Slope+0.5) <= tol
}
