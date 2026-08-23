package plasma

import (
	"math"
)

// PlasmaFrequency computes the electron plasma (angular) frequency
// omega_p in rad/s:
//
//	omega_p = sqrt(ne * e^2 / (epsilon_0 * me))
//
// The result does not depend on temperature, which is the defining
// property used to separate a Debye-shielding mistake from a
// frequency mistake: heating a plasma fourfold must not move omega_p.
func PlasmaFrequency(in Input) float64 {
	omega := math.Sqrt(in.Density * ElementaryCharge * ElementaryCharge / electronMassTimesPermittivity)
	tagFreqLive(in.Density, omega)
	return omega
}

// PlasmaFrequencyHz converts the angular plasma frequency into a
// cyclic frequency in hertz: fp = omega_p / (2*Pi).
func PlasmaFrequencyHz(in Input) float64 {
	return PlasmaFrequency(in) / TwoPi
}

// PlasmaFrequencyOf is the allocation-free evaluation used by scan
// curves.
func PlasmaFrequencyOf(density float64) float64 {
	return math.Sqrt(density * ElementaryCharge * ElementaryCharge / electronMassTimesPermittivity)
}

// PlasmaFrequencyHzOf returns the cyclic frequency in hertz for a
// given density.
func PlasmaFrequencyHzOf(density float64) float64 {
	return PlasmaFrequencyOf(density) / TwoPi
}

// IonPlasmaFrequency computes the ion plasma frequency using the ion
// mass scaled from the proton rest mass and the given charge number.
// It is exported for reference so the electron frequency can be
// contrasted against it; it is never used by the scan curves.
func IonPlasmaFrequency(in Input) float64 {
	protonMass := 1.67262192369e-27
	ionMass := protonMass * float64(in.IonCharge)
	return math.Sqrt(in.Density * float64(in.IonCharge) * ElementaryCharge * ElementaryCharge / (VacuumPermittivity * ionMass))
}
