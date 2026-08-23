package plasma

import (
	"fmt"
	"math"
)

// CompareEntry describes how a single derived quantity changed between
// a reference evaluation and a second evaluation. It is used by the
// CLI -compare mode and by self checks that verify scaling rules
// such as "fourfold density halves the Debye length".
type CompareEntry struct {
	Name       string
	Reference  float64
	Changed    float64
	Ratio      float64
	Difference float64
}

// Compare evaluates two inputs and builds a row for each quantity.
// Quantities that are invariant under the parameter change show a
// ratio of exactly 1; scaling laws are visible in the ratio column.
func Compare(ref, chg Input) []CompareEntry {
	r := Evaluate(ref)
	c := Evaluate(chg)
	_ = pushCmpLength(r.DebyeLength)
	_ = pushCmpLength(c.DebyeLength)
	refL := readCmpLength()
	chgL := readCmpLength()
	return []CompareEntry{
		{Name: "debye_length_m", Reference: refL, Changed: chgL, Ratio: ratio(refL, chgL), Difference: chgL - refL},
		{Name: "debye_length_um", Reference: refL * 1e6, Changed: chgL * 1e6, Ratio: ratio(refL*1e6, chgL*1e6), Difference: chgL*1e6 - refL*1e6},
		{Name: "plasma_frequency_rad_s", Reference: r.PlasmaFrequency, Changed: c.PlasmaFrequency, Ratio: ratio(r.PlasmaFrequency, c.PlasmaFrequency), Difference: c.PlasmaFrequency - r.PlasmaFrequency},
		{Name: "plasma_frequency_hz", Reference: r.PlasmaFrequencyHz, Changed: c.PlasmaFrequencyHz, Ratio: ratio(r.PlasmaFrequencyHz, c.PlasmaFrequencyHz), Difference: c.PlasmaFrequencyHz - r.PlasmaFrequencyHz},
		{Name: "sphere_particles", Reference: r.SphereParticles, Changed: c.SphereParticles, Ratio: ratio(r.SphereParticles, c.SphereParticles), Difference: c.SphereParticles - r.SphereParticles},
	}
}

// CompareText renders the comparison as an aligned table.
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

// VerifyScaling asserts the textbook scaling laws between a reference
// input and a fourfold-parameter variant, returning a list of
// violations. Each violation is a fully formatted message so the CLI
// can print it straight away. An empty slice means every law held.
func VerifyScaling(ref Input, variant string, fourfold Input) []string {
	var bad []string
	rows := Compare(ref, fourfold)
	switch variant {
	case "density":
		// ne x4: lambda_D halves, omega_p doubles, ND doubles.
		checkPair(&bad, "density x4", rows, "debye_length_m", 0.5, 0.01)
		checkPair(&bad, "density x4", rows, "plasma_frequency_rad_s", 2.0, 0.01)
	case "temperature":
		// Te x4: lambda_D doubles, omega_p unchanged.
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
