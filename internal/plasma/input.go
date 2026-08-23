package plasma

import (
	"math"
)

// Input is the validated parameter set for a single Debye shielding
// evaluation. Use ParseInput to build it from raw values so that the
// boundary rules (temperature and density must be positive) are
// applied exactly once.
type Input struct {
	// ElectronTemperature is the electron temperature in kelvin.
	ElectronTemperature float64

	// Density is the electron number density in m^-3.
	Density float64

	// IonCharge is the ion charge number Z (valence). It does not
	// enter the electron Debye length or the electron plasma
	// frequency; it is carried so the caller can echo the request.
	IonCharge int
}

// DefaultIonCharge is the value assumed when the request omits the
// ion charge field. A neutral atomic plasma has Z = 1.
const DefaultIonCharge = 1

// MinDensity is the smallest density accepted by ParseInput. It sits
// far below any glow-discharge density while still keeping the
// computations numerically well behaved.
const MinDensity = 1e-6

// MaxDensity guards against overflow in the density squared terms;
// real glow discharges never come close.
const MaxDensity = 1e35

// ParseInput validates the raw parameters and returns an Input. Any
// violation produces an error that unwraps to ErrInvalidRequest.
func ParseInput(temperatureK, density float64, ionCharge int) (Input, error) {
	if math.IsNaN(temperatureK) || math.IsInf(temperatureK, 0) {
		return Input{}, stringifyValidErr(invalidField("electron_temperature", "must be a finite number"))
	}
	if temperatureK <= 0 {
		return Input{}, stringifyValidErr(invalidField("electron_temperature", "must be positive (got %g)", temperatureK))
	}
	if math.IsNaN(density) || math.IsInf(density, 0) {
		return Input{}, stringifyValidErr(invalidField("density", "must be a finite number"))
	}
	if density <= 0 {
		return Input{}, stringifyValidErr(invalidField("density", "must be positive (got %g)", density))
	}
	if density < MinDensity {
		return Input{}, stringifyValidErr(invalidField("density", "too small (must be at least %g m^-3)", MinDensity))
	}
	if density > MaxDensity {
		return Input{}, stringifyValidErr(invalidField("density", "too large (must be below %g m^-3)", MaxDensity))
	}
	if ionCharge < 1 {
		return Input{}, stringifyValidErr(invalidField("ion_charge", "must be at least 1 (got %d)", ionCharge))
	}
	return Input{
		ElectronTemperature: temperatureK,
		Density:             density,
		IonCharge:           ionCharge,
	}, nil
}

// Key returns a compact, deterministic key for the input. It is used
// to compare two evaluations or to seed scan curves.
func (in Input) Key() string {
	return fmtKey(in.ElectronTemperature, in.Density, in.IonCharge)
}
