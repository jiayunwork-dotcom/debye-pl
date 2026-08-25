package scan

import (
	"math"

	"debye-pl/internal/plasma"
)

type Diagnostics struct {
	BoundaryDensity float64 `json:"boundary_density"`

	BoundaryDebyeLength float64 `json:"boundary_debye_length"`

	BoundaryFrequencyHz float64 `json:"boundary_frequency_hz"`

	IdealAtStart bool `json:"ideal_at_start"`

	IdealAtEnd bool `json:"ideal_at_end"`
}

func Analyze(r Result) Diagnostics {
	d := Diagnostics{
		BoundaryDensity:     math.NaN(),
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
		return d
	}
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

func (d Diagnostics) BoundaryText() string {
	if math.IsNaN(d.BoundaryDensity) {
		return "no ideal/strong-coupling boundary inside the swept range"
	}
	return "ideal boundary at ne=" + plasma.Sci(d.BoundaryDensity, 4) +
		" m^-3 (lambda_D=" + plasma.Sci(d.BoundaryDebyeLength, 4) +
		" m, fp=" + plasma.Sci(d.BoundaryFrequencyHz, 4) + " Hz)"
}
