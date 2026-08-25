package plasma

import (
	"fmt"
	"math"
)

func SelfCheck() []string {
	var bad []string

	glow, err := ParseInput(2e4, 1e16, 1)
	if err != nil {
		bad = append(bad, fmt.Sprintf("glow case does not parse: %v", err))
	} else {
		ld := DebyeLength(glow)
		if ld < 1e-6 || ld > 1e-3 {
			bad = append(bad, fmt.Sprintf("glow Debye length %.4g m is not micrometre scale", ld))
		}
		nd := DebyeSphereParticles(glow)
		if nd < 1 {
			bad = append(bad, fmt.Sprintf("glow N_D = %.4g, must be >> 1", nd))
		}
	}

	if v := DensityQuadrupled(glow).Verify(); len(v) != 0 {
		bad = append(bad, v...)
	}
	if v := TemperatureQuadrupled(glow).Verify(); len(v) != 0 {
		bad = append(bad, v...)
	}

	for _, ne := range []float64{1e14, 1e16, 1e18} {
		in, err := ParseInput(1e4, ne, 1)
		if err != nil {
			bad = append(bad, fmt.Sprintf("ne=%g: %v", ne, err))
			continue
		}
		if !isFinitePositive(DebyeLength(in)) {
			bad = append(bad, fmt.Sprintf("ne=%g: Debye length not finite positive", ne))
		}
		if !isFinitePositive(PlasmaFrequency(in)) {
			bad = append(bad, fmt.Sprintf("ne=%g: plasma frequency not finite positive", ne))
		}
	}
	return bad
}

func SelfCheckOK() bool {
	return len(SelfCheck()) == 0
}

func isFinitePositive(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
