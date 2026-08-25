package scan

import (
	"debye-pl/internal/plasma"
)

type Point struct {
	Density float64 `json:"density"`

	DebyeLength float64 `json:"debye_length"`

	DebyeLengthUm float64 `json:"debye_length_um"`

	PlasmaFrequencyHz float64 `json:"plasma_frequency_hz"`

	Ideal bool `json:"ideal"`
}

type Result struct {
	Options Options
	Points  []Point
}

func (r Result) Len() int {
	return len(r.Points)
}

func (r Result) First() Point {
	if len(r.Points) == 0 {
		return Point{}
	}
	return r.Points[0]
}

func (r Result) Last() Point {
	if len(r.Points) == 0 {
		return Point{}
	}
	return r.Points[len(r.Points)-1]
}

func (r Result) DebyeLengths() []float64 {
	out := make([]float64, len(r.Points))
	for i, p := range r.Points {
		out[i] = p.DebyeLength
	}
	return out
}

func (r Result) IdealCount() int {
	n := 0
	for _, p := range r.Points {
		if p.Ideal {
			n++
		}
	}
	return n
}

func (r Result) StrongCouplingCount() int {
	return r.Len() - r.IdealCount()
}

func EvaluateSingle(opts Options, density float64) (plasma.Result, error) {
	in, err := plasma.ParseInput(opts.ElectronTemperature, density, plasma.DefaultIonCharge)
	if err != nil {
		return plasma.Result{}, err
	}
	return plasma.Evaluate(in), nil
}
