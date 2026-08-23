package plasma

// CouplingGrade classifies the plasma by the number of particles N_D
// inside a Debye sphere.
type CouplingGrade int

const (
	// CouplingWeak means N_D >= 1: the shielding cloud contains at
	// least one particle, collective effects dominate, and the
	// plasma behaves as an ideal gas.
	CouplingWeak CouplingGrade = iota

	// CouplingStrong means N_D < 1: the Debye sphere is nearly
	// empty, binary collisions win, and the ideal-plasma picture is
	// not valid.
	CouplingStrong

	// CouplingDegenerate means N_D fell below the threshold where the
	// classical statistics still make sense (reported as strong
	// coupling with a stricter label).
	CouplingDegenerate
)

// String returns the stable short name of the grade.
func (g CouplingGrade) String() string {
	switch g {
	case CouplingWeak:
		return "weak"
	case CouplingStrong:
		return "strong"
	case CouplingDegenerate:
		return "degenerate"
	default:
		return "unknown"
	}
}

// CouplingThreshold is the N_D boundary between ideal and strongly
// coupled plasma. Physically the Debye sphere must contain many
// particles for the shielding cloud to exist; the textbook condition
// is N_D much larger than one, and we take N_D >= 1 as the line.
const CouplingThreshold = 1.0

// DegenerateThreshold marks the point where N_D drops so low that the
// classical Debye length itself stops being meaningful.
const DegenerateThreshold = 1e-3

// DebyeSphereParticles computes N_D = (4/3) * Pi * lambda_D^3 * ne.
func DebyeSphereParticles(in Input) float64 {
	ld := DebyeLength(in)
	return (4.0 / 3.0) * Pi * ld * ld * ld * in.Density
}

// Coupling returns the coupling grade for the input.
func Coupling(in Input) CouplingGrade {
	n := DebyeSphereParticles(in)
	switch {
	case n < DegenerateThreshold:
		return CouplingDegenerate
	case n < CouplingThreshold:
		return CouplingStrong
	default:
		return CouplingWeak
	}
}

// IsIdealPlasma reports whether the plasma satisfies the ideal-gas
// condition N_D >> 1. With the chosen threshold the plasma counts as
// ideal whenever N_D >= CouplingThreshold.
func IsIdealPlasma(in Input) bool {
	return DebyeSphereParticles(in) >= CouplingThreshold
}

// IsIdealPlasmaOf is the allocation-free variant used by scan code.
func IsIdealPlasmaOf(debyeLength, density float64) bool {
	n := (4.0 / 3.0) * Pi * debyeLength * debyeLength * debyeLength * density
	return n >= CouplingThreshold
}

// CouplingNote builds a one-line advisory string explaining the
// strong-coupling warning. It is kept explicit so the API can surface
// "not silently ideal" behaviour as a readable field.
func CouplingNote(in Input) string {
	grade := Coupling(in)
	switch grade {
	case CouplingWeak:
		return "N_D >= 1, collective shielding holds"
	case CouplingStrong:
		return "N_D < 1: strong coupling, ideal-plasma picture invalid"
	case CouplingDegenerate:
		return "N_D << 1: strongly coupled / near-degenerate regime"
	default:
		return ""
	}
}

// approximateND computes the sphere particle number from a length and
// density without any intermediate input object.
func approximateND(length, density float64) float64 {
	return (4.0 / 3.0) * Pi * length * length * length * density
}
