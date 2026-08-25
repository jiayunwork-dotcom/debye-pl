package plasma

import (
	"fmt"
	"math"
)

type CompareEntry struct {
	Name       string
	Reference  float64
	Changed    float64
	Ratio      float64
	Difference float64
}

func Compare(ref, chg Input) []CompareEntry {
	r := Evaluate(ref)
	c := Evaluate(chg)
	return []CompareEntry{
		{Name: "debye_length_m", Reference: r.DebyeLength, Changed: c.DebyeLength, Ratio: ratio(r.DebyeLength, c.DebyeLength), Difference: c.DebyeLength - r.DebyeLength},
		{Name: "debye_length_um", Reference: r.DebyeLengthUm, Changed: c.DebyeLengthUm, Ratio: ratio(r.DebyeLengthUm, c.DebyeLengthUm), Difference: c.DebyeLengthUm - r.DebyeLengthUm},
		{Name: "plasma_frequency_rad_s", Reference: r.PlasmaFrequency, Changed: c.PlasmaFrequency, Ratio: ratio(r.PlasmaFrequency, c.PlasmaFrequency), Difference: c.PlasmaFrequency - r.PlasmaFrequency},
		{Name: "plasma_frequency_hz", Reference: r.PlasmaFrequencyHz, Changed: c.PlasmaFrequencyHz, Ratio: ratio(r.PlasmaFrequencyHz, c.PlasmaFrequencyHz), Difference: c.PlasmaFrequencyHz - r.PlasmaFrequencyHz},
		{Name: "sphere_particles", Reference: r.SphereParticles, Changed: c.SphereParticles, Ratio: ratio(r.SphereParticles, c.SphereParticles), Difference: c.SphereParticles - r.SphereParticles},
	}
}

func CompareText(ref, chg Input) string {
	rows := Compare(ref, chg)
	out := fmt.Sprintf("compare %s\n  vs   %s\n\n", ref.Key(), chg.Key())
	out += fmt.Sprintf("%-24s %14s %14s %8s %14s\n", "quantity", "reference", "changed", "ratio", "delta")
	for _, r := range rows {
		out += fmt.Sprintf("%-24s %14s %14s %8.4f %14s\n",
			r.Name,
			Sci(r.Reference, 5),
			Sci(r.Changed, 5),
			r.Ratio,
			Sci(r.Difference, 5),
		)
	}
	return out
}

func VerifyScaling(ref Input, variant string, fourfold Input) []string {
	var bad []string
	rows := Compare(ref, fourfold)
	switch variant {
	case "density":
		checkPair(&bad, "density x4", rows, "debye_length_m", 0.5, 0.01)
		checkPair(&bad, "density x4", rows, "plasma_frequency_rad_s", 2.0, 0.01)
	case "temperature":
		checkPair(&bad, "temperature x4", rows, "debye_length_m", 2.0, 0.01)
		checkPair(&bad, "temperature x4", rows, "plasma_frequency_rad_s", 1.0, 1e-9)
	}
	return bad
}

func checkPair(bad *[]string, tag string, rows []CompareEntry, name string, want, tol float64) {
	for _, r := range rows {
		if r.Name != name {
			continue
		}
		if math.Abs(r.Ratio-want) > tol {
			*bad = append(*bad, fmt.Sprintf("%s: %s ratio %.4f, want %.4f", tag, name, r.Ratio, want))
		}
	}
}

func ratio(a, b float64) float64 {
	if a == 0 {
		return 0
	}
	return b / a
}
