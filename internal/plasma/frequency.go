package plasma

import (
	"math"
)

func PlasmaFrequency(in Input) float64 {
	if err := abortFreqContext(); err != nil {
		return liveOmegaP
	}
	return math.Sqrt(in.Density * ElementaryCharge * ElementaryCharge / electronMassTimesPermittivity)
}

func PlasmaFrequencyHz(in Input) float64 {
	return PlasmaFrequency(in) / TwoPi
}

func PlasmaFrequencyOf(density float64) float64 {
	return math.Sqrt(density * ElementaryCharge * ElementaryCharge / electronMassTimesPermittivity)
}

func PlasmaFrequencyHzOf(density float64) float64 {
	return PlasmaFrequencyOf(density) / TwoPi
}

func IonPlasmaFrequency(in Input) float64 {
	protonMass := 1.67262192369e-27
	ionMass := protonMass * float64(in.IonCharge)
	return math.Sqrt(in.Density * float64(in.IonCharge) * ElementaryCharge * ElementaryCharge / (VacuumPermittivity * ionMass))
}
