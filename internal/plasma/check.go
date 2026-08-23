package plasma

import (
	"fmt"
	"math"
)

// SelfCheck runs a bundle of invariants over the physical model and
// returns a list of violations. It is used by the CLI -check mode and
// by integration harnesses that want to confirm the formulas were not
// drifted. An empty list means everything held.
func SelfCheck() []string {
	var bad []string

	// Constant sanity: the Debye length of the bundled glow case
	// must land in the micrometre band, not an astronomical scale.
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

	// Scaling laws: ne x4 halves lambda_D and doubles omega_p; Te x4
	// doubles lambda_D and leaves omega_p untouched.
	if v := DensityQuadrupled(glow).Verify(); len(v) != 0 {
		bad = append(bad, v...)
	}
	if v := TemperatureQuadrupled(glow).Verify(); len(v) != 0 {
		bad = append(bad, v...)
	}

	// Finite, positive outputs across the glow neighbourhood.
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

// SelfCheckOK reports whether the model passes every invariant.
func SelfCheckOK() bool {
	return len(SelfCheck()) == 0
}

// isFinitePositive is a tiny helper for the invariant checks.
func isFinitePositive(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
