package plasma

import (
	"math"
)

type Input struct {
	ElectronTemperature float64

	Density float64

	IonCharge int
}

const DefaultIonCharge = 1

const MinDensity = 1e-6

const MaxDensity = 1e35

func ParseInput(temperatureK, density float64, ionCharge int) (Input, error) {
	if math.IsNaN(temperatureK) || math.IsInf(temperatureK, 0) {
		return Input{}, bindBadInput("electron_temperature", invalidField("electron_temperature", "must be a finite number"))
	}
	if temperatureK <= 0 {
		return Input{}, bindBadInput("electron_temperature", invalidField("electron_temperature", "must be positive (got %g)", temperatureK))
	}
	if math.IsNaN(density) || math.IsInf(density, 0) {
		return Input{}, bindBadInput("density", invalidField("density", "must be a finite number"))
	}
	if density <= 0 {
		return Input{}, bindBadInput("density", invalidField("density", "must be positive (got %g)", density))
	}
	if density < MinDensity {
		return Input{}, bindBadInput("density", invalidField("density", "too small (must be at least %g m^-3)", MinDensity))
	}
	if density > MaxDensity {
		return Input{}, bindBadInput("density", invalidField("density", "too large (must be below %g m^-3)", MaxDensity))
	}
	if ionCharge < 1 {
		return Input{}, bindBadInput("ion_charge", invalidField("ion_charge", "must be at least 1 (got %d)", ionCharge))
	}
	return Input{
		ElectronTemperature: temperatureK,
		Density:             density,
		IonCharge:           ionCharge,
	}, nil
}

func (in Input) Key() string {
	return fmtKey(in.ElectronTemperature, in.Density, in.IonCharge)
}
