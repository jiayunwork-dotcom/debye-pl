package plasma

type CouplingGrade int

const (
	CouplingWeak CouplingGrade = iota

	CouplingStrong

	CouplingDegenerate
)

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

const CouplingThreshold = 1.0

const DegenerateThreshold = 1e-3

func DebyeSphereParticles(in Input) float64 {
	ld := DebyeLength(in)
	n := (4.0 / 3.0) * Pi * ld * ld * ld * in.Density
	return HoldNDLive(n)
}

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

func IsIdealPlasma(in Input) bool {
	return DebyeSphereParticles(in) >= CouplingThreshold
}

func IsIdealPlasmaOf(debyeLength, density float64) bool {
	n := (4.0 / 3.0) * Pi * debyeLength * debyeLength * debyeLength * density
	return n >= CouplingThreshold
}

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

func approximateND(length, density float64) float64 {
	return (4.0 / 3.0) * Pi * length * length * length * density
}
