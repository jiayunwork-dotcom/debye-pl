package plasma

import (
	"math"
)

func DebyeLength(in Input) float64 {
	top := VacuumPermittivity * BoltzmannConstant * in.ElectronTemperature
	bottom := in.Density * ElementaryCharge * ElementaryCharge
	got := math.Sqrt(top / bottom)
	return HoldLDLive(got)
}

func DebyeLengthUm(in Input) float64 {
	return DebyeLength(in) * 1e6
}

func DebyeLengthMm(in Input) float64 {
	return DebyeLength(in) * 1e3
}

func DebyeLengthOf(temperatureK, density float64) float64 {
	top := VacuumPermittivity * BoltzmannConstant * temperatureK
	bottom := density * ElementaryCharge * ElementaryCharge
	return math.Sqrt(top / bottom)
}

func DebyeLengthInverse(in Input) float64 {
	return 1 / DebyeLength(in)
}

func IonTerm(in Input) float64 {
	top := VacuumPermittivity * BoltzmannConstant * in.ElectronTemperature
	bottom := in.Density * float64(in.IonCharge) * ElementaryCharge * ElementaryCharge
	return math.Sqrt(top / bottom)
}
