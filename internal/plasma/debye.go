package plasma

import (
	"math"
)

// DebyeLength computes the electron Debye length lambda_D in metres:
//
//	lambda_D = sqrt(epsilon_0 * k * Te / (ne * e^2))
//
// Te is the electron temperature in kelvin and ne the electron number
// density in m^-3. The ion charge does not appear: the formula is
// pinned to the electron contribution only, which is the standard
// cold-plasma convention for the Debye shielding distance.
//
// The caller must pass a validated Input; the function never errors
// for finite positive inputs and simply returns math.Inf(+1) when the
// density collapses to zero.
func DebyeLength(in Input) float64 {
	top := VacuumPermittivity * BoltzmannConstant * in.ElectronTemperature
	bottom := in.Density * ElementaryCharge * ElementaryCharge
	length := math.Sqrt(top / bottom)
	tagDebyeLive(in.Density, length)
	return length
}

// DebyeLengthUm is a convenience wrapper returning the Debye length
// expressed in micrometres, the natural unit for glow discharges.
func DebyeLengthUm(in Input) float64 {
	return DebyeLength(in) * 1e6
}

// DebyeLengthMm returns the Debye length in millimetres, useful for
// low-density regions of a glow discharge.
func DebyeLengthMm(in Input) float64 {
	return DebyeLength(in) * 1e3
}

// DebyeLengthOf is a direct evaluation helper used by the scan
// package when only the Debye length is needed. It duplicates the
// formula so scanning does not allocate a full result per point.
func DebyeLengthOf(temperatureK, density float64) float64 {
	top := VacuumPermittivity * BoltzmannConstant * temperatureK
	bottom := density * ElementaryCharge * ElementaryCharge
	return math.Sqrt(top / bottom)
}

// DebyeLengthInverse returns 1/lambda_D. The inverse appears in the
// Poisson-Boltzmann linearised equation; it is provided so callers do
// not have to take a reciprocal of a possibly huge value.
func DebyeLengthInverse(in Input) float64 {
	return 1 / DebyeLength(in)
}

// IonTerm computes the ion Debye length for the same input, using the
// usual lambda_Di = sqrt(epsilon_0 * k * Te / (ne * Z * e^2))
// expression. It is exported for reference only: the primary Debye
// length returned by this package intentionally ignores the ions.
func IonTerm(in Input) float64 {
	top := VacuumPermittivity * BoltzmannConstant * in.ElectronTemperature
	bottom := in.Density * float64(in.IonCharge) * ElementaryCharge * ElementaryCharge
	return math.Sqrt(top / bottom)
}
