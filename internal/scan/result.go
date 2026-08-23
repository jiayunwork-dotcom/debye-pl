package scan

import (
	"debye-pl/internal/plasma"
)

// Point is one sample of the density sweep.
type Point struct {
	// Density in m^-3.
	Density float64 `json:"density"`

	// DebyeLength in metres.
	DebyeLength float64 `json:"debye_length"`

	// DebyeLengthUm in micrometres.
	DebyeLengthUm float64 `json:"debye_length_um"`

	// PlasmaFrequencyHz in hertz.
	PlasmaFrequencyHz float64 `json:"plasma_frequency_hz"`

	// Ideal marks samples whose Debye sphere holds enough particles.
	Ideal bool `json:"ideal"`
}

// Result is the full curve of a density sweep.
type Result struct {
	Options Options
	Points  []Point
}

// Len returns the number of curve points.
func (r Result) Len() int {
	return len(r.Points)
}

// First returns the first point of the curve.
func (r Result) First() Point {
	if len(r.Points) == 0 {
		return Point{}
	}
	return r.Points[0]
}

// Last returns the final point of the curve.
func (r Result) Last() Point {
	if len(r.Points) == 0 {
		return Point{}
	}
	return r.Points[len(r.Points)-1]
}

// DebyeLengths extracts the length column as a plain slice.
func (r Result) DebyeLengths() []float64 {
	out := make([]float64, len(r.Points))
	for i, p := range r.Points {
		out[i] = p.DebyeLength
	}
	return out
}

// IdealCount returns how many samples satisfy the ideal-plasma test.
func (r Result) IdealCount() int {
	n := 0
	for _, p := range r.Points {
		if p.Ideal {
			n++
		}
	}
	return n
}

// StrongCouplingCount returns the samples where N_D < 1; those are
// the points where the ideal-gas picture is explicitly invalid.
func (r Result) StrongCouplingCount() int {
	return r.Len() - r.IdealCount()
}

// EvaluateSingle is a helper for callers that need one evaluation
// inside a sweep context (for instance a highlighted marker).
func EvaluateSingle(opts Options, density float64) (plasma.Result, error) {
	in, err := plasma.ParseInput(opts.ElectronTemperature, density, plasma.DefaultIonCharge)
	if err != nil {
		return plasma.Result{}, err
	}
	return plasma.Evaluate(in), nil
}
