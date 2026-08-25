package plasma

import (
	"fmt"
)

type Result struct {
	Input Input

	DebyeLength float64

	DebyeLengthUm float64

	PlasmaFrequency float64

	PlasmaFrequencyHz float64

	SphereParticles float64

	IdealPlasma bool

	Coupling CouplingGrade

	CouplingNote string
}

func Evaluate(in Input) Result {
	ld := DebyeLength(in)
	nd := DebyeSphereParticles(in)
	return Result{
		Input:             in,
		DebyeLength:       ld,
		DebyeLengthUm:     ld * 1e6,
		PlasmaFrequency:   PlasmaFrequency(in),
		PlasmaFrequencyHz: PlasmaFrequencyHz(in),
		SphereParticles:   nd,
		IdealPlasma:       IsIdealPlasma(in),
		Coupling:          Coupling(in),
		CouplingNote:      CouplingNote(in),
	}
}

func EvaluateFrom(temperatureK, density float64, ionCharge int) (Result, error) {
	in, err := ParseInput(temperatureK, density, ionCharge)
	if err != nil {
		return Result{}, err
	}
	return Evaluate(in), nil
}

func (r Result) DebyeLengthAccessors() (float64, float64) {
	return r.DebyeLength, r.DebyeLengthUm
}

func (r Result) Summary() string {
	state := "ideal"
	if !r.IdealPlasma {
		state = "strong coupling"
	}
	return fmt.Sprintf(
		"Te=%g K ne=%g m^-3 Z=%d -> lambda_D=%.4g m (%.4g um) fp=%.4g Hz ND=%.4g (%s)",
		r.Input.ElectronTemperature,
		r.Input.Density,
		r.Input.IonCharge,
		r.DebyeLength,
		r.DebyeLengthUm,
		r.PlasmaFrequencyHz,
		r.SphereParticles,
		state,
	)
}

func (r Result) String() string {
	grade := r.Coupling.String()
	state := "ideal plasma"
	if !r.IdealPlasma {
		state = "strongly coupled (NOT ideal)"
	}
	out := fmt.Sprintf("Debye shielding evaluation\n")
	out += fmt.Sprintf("  electron temperature : %g K\n", r.Input.ElectronTemperature)
	out += fmt.Sprintf("  electron density     : %g m^-3\n", r.Input.Density)
	out += fmt.Sprintf("  ion charge           : %d\n", r.Input.IonCharge)
	out += fmt.Sprintf("  debye length         : %g m (%g um)\n", r.DebyeLength, r.DebyeLengthUm)
	out += fmt.Sprintf("  plasma frequency     : %g rad/s (%g Hz)\n", r.PlasmaFrequency, r.PlasmaFrequencyHz)
	out += fmt.Sprintf("  particles in sphere  : %g\n", r.SphereParticles)
	out += fmt.Sprintf("  state                : %s (%s)\n", state, grade)
	out += fmt.Sprintf("  note                 : %s\n", r.CouplingNote)
	return out
}
