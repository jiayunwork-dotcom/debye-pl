package plasma

import (
	"fmt"
)

// describeUnit wraps a scaled value and unit for prose.
type describeUnit struct {
	value float64
	unit  string
}

// DescribeResult turns an evaluation into a short prose paragraph
// suitable for the CLI and for the Web page's status line.
func DescribeResult(r Result) string {
	scaled, unit := formatLength(r.DebyeLength)
	state := "an ideal plasma"
	if !r.IdealPlasma {
		state = "a strongly coupled plasma"
	}
	return fmt.Sprintf(
		"At Te=%g K and ne=%g m^-3 the shielding cloud extends %.4g %s; "+
			"the plasma oscillates at fp=%.4g Hz and the Debye sphere holds %g electrons, so this is %s.",
		r.Input.ElectronTemperature,
		r.Input.Density,
		scaled,
		unit,
		r.PlasmaFrequencyHz,
		r.SphereParticles,
		state,
	)
}

// DescribeIonEffect explains what the ion charge does to the lengths,
// contrasting the electron Debye length with the ion variant. It
// documents the deliberate exclusion of the ion term from the primary
// quantity.
func DescribeIonEffect(in Input) string {
	ion := IonTerm(in)
	electron := DebyeLength(in)
	return fmt.Sprintf(
		"Ion charge Z=%d is reported but not mixed into lambda_D: the electron length stays %.4g m "+
			"while the reference ion length for Z=%d would be %.4g m.",
		in.IonCharge,
		electron,
		in.IonCharge,
		ion,
	)
}

// DescribeScanHead renders the header block of a scan summary.
func DescribeScanHead(densityStart, densityEnd float64, samples int, te float64) string {
	return fmt.Sprintf(
		"Density scan from %s to %s m^-3 over %d samples at Te=%g K",
		Sci(densityStart, 3),
		Sci(densityEnd, 3),
		samples,
		te,
	)
}
