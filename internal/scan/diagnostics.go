package scan

import (
	"math"

	"debye-pl/internal/plasma"
)

// Diagnostics locates where along the sweep the plasma crosses the
// ideal boundary (N_D = 1) and reports the density, length and
// frequency at that point. It is the numeric answer to "below which
// density does the ideal-gas picture break down?".
type Diagnostics struct {
	// BoundaryDensity is the density where N_D == 1, or NaN when the
	// whole swept range is on one side of the boundary.
	BoundaryDensity float64 `json:"boundary_density"`

	// BoundaryDebyeLength is lambda_D at the boundary density.
	BoundaryDebyeLength float64 `json:"boundary_debye_length"`

	// BoundaryFrequencyHz is fp at the boundary density.
	BoundaryFrequencyHz float64 `json:"boundary_frequency_hz"`

	// IdealAtStart reports whether the low-density end is ideal.
	IdealAtStart bool `json:"ideal_at_start"`

	// IdealAtEnd reports whether the high-density end is ideal.
	IdealAtEnd bool `json:"ideal_at_end"`
}

// Analyze runs the boundary search on the curve. The threshold N_D =
// 1 translates into a fixed density because N_D scales as
// ne^(-1/2) * Te^(3/2) once lambda_D is substituted.
func Analyze(r Result) Diagnostics {
	d := Diagnostics{
		BoundaryDensity:    math.NaN(),
		BoundaryDebyeLength: math.NaN(),
		BoundaryFrequencyHz: math.NaN(),
	}
	if r.Len() == 0 {
		return d
	}
	start := r.First()
	end := r.Last()
	d.IdealAtStart = start.Ideal
	d.IdealAtEnd = end.Ideal

	if start.Ideal == end.Ideal {
		// No crossing inside the range.
		return d
	}
	// Binary search between the first and last sample using the
	// monotone relation between density and N_D.
	lo := 0
	hi := r.Len() - 1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if r.Points[mid].Ideal {
			lo = mid
		} else {
			hi = mid
		}
	}
	d.BoundaryDensity = math.Sqrt(r.Points[lo].Density * r.Points[hi].Density)
	in, err := plasma.ParseInput(r.Options.ElectronTemperature, d.BoundaryDensity, plasma.DefaultIonCharge)
	if err == nil {
		d.BoundaryDebyeLength = plasma.DebyeLength(in)
		d.BoundaryFrequencyHz = plasma.PlasmaFrequencyHz(in)
	}
	return d
}

// BoundaryText renders the diagnostics as a line of prose.
func (d Diagnostics) BoundaryText() string {
	if math.IsNaN(d.BoundaryDensity) {
		return "no ideal/strong-coupling boundary inside the swept range"
	}
	return "ideal boundary at ne=" + plasma.Sci(d.BoundaryDensity, 4) +
		" m^-3 (lambda_D=" + plasma.Sci(d.BoundaryDebyeLength, 4) +
		" m, fp=" + plasma.Sci(d.BoundaryFrequencyHz, 4) + " Hz)"
}
