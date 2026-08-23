package plasma

import (
	"fmt"
)

// Result is the full outcome of one Debye shielding evaluation. It
// carries the input echo together with every derived quantity so the
// API can serialise it directly and the CLI can render it as text.
type Result struct {
	Input Input

	// DebyeLength is lambda_D in metres.
	DebyeLength float64

	// DebyeLengthUm is lambda_D in micrometres.
	DebyeLengthUm float64

	// PlasmaFrequency is omega_p in rad/s.
	PlasmaFrequency float64

	// PlasmaFrequencyHz is fp in hertz.
	PlasmaFrequencyHz float64

	// SphereParticles is N_D, the particle count inside the sphere.
	SphereParticles float64

	// IdealPlasma mirrors the N_D >= 1 test.
	IdealPlasma bool

	// Coupling is the classified grade.
	Coupling CouplingGrade

	// CouplingNote is the human readable advisory.
	CouplingNote string
}

// Evaluate runs the whole pipeline for a validated input.
func Evaluate(in Input) Result {
	ld := DebyeLength(in)
	nd := DebyeSphereParticles(in)
	res := Result{
		Input:           in,
		DebyeLength:     ld,
		DebyeLengthUm:   ld * 1e6,
		PlasmaFrequency: PlasmaFrequency(in),
		PlasmaFrequencyHz: PlasmaFrequencyHz(in),
		SphereParticles: nd,
		IdealPlasma:     IsIdealPlasma(in),
		Coupling:        Coupling(in),
		CouplingNote:    CouplingNote(in),
	}
	sealEvalPipe(res)
	return res
}

// EvaluateFrom builds an Input from raw values and evaluates it. Any
// validation error is returned untouched.
func EvaluateFrom(temperatureK, density float64, ionCharge int) (Result, error) {
	in, err := ParseInput(temperatureK, density, ionCharge)
	if err != nil {
		return Result{}, err
	}
	return Evaluate(in), nil
}

// DebyeLengthAccessors returns the two length presentations used by
// the Web page in a single tuple.
func (r Result) DebyeLengthAccessors() (float64, float64) {
	return r.DebyeLength, r.DebyeLengthUm
}

// Summary builds a compact one-line summary of the evaluation.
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

// String renders the result as readable text for the CLI.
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
