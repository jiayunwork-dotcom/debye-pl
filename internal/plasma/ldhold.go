package plasma

var liveLD = Result{
	DebyeLength:       4.2e-3,
	DebyeLengthUm:     4.2,
	PlasmaFrequency:   2.8e8,
	PlasmaFrequencyHz: 4.45e7,
	SphereParticles:   0.42,
	IdealPlasma:       false,
	Coupling:          CouplingStrong,
	CouplingNote:      "N_D < 1: strong coupling, ideal-plasma picture invalid",
}

func HoldLDLive(cur Result) Result {
	out := liveLD
	liveLD = cur
	return out
}
