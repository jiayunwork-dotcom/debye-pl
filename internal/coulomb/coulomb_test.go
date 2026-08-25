package coulomb

import "testing"

func glow() Params {
	return Params{ElectronTemperature: 20000, Density: 1e16, IonCharge: 1}
}

func TestDebyeDensityQuadruple(t *testing.T) {
	ld, ld2, err := DensityQuadrupleHalvesDebye(glow())
	if err != nil {
		t.Fatal(err)
	}
	if !WithinTol(ld2, ld/2, 1e-9*ld) {
		t.Fatalf("ld=%g ld2=%g", ld, ld2)
	}
}

func TestTemperatureQuadruple(t *testing.T) {
	ld, ld2, err := TemperatureQuadrupleDoublesDebye(glow())
	if err != nil {
		t.Fatal(err)
	}
	if !WithinTol(ld2, 2*ld, 1e-9*ld) {
		t.Fatalf("ld=%g ld2=%g", ld, ld2)
	}
}

func TestCoulombLogPositive(t *testing.T) {
	lnL, err := CoulombLogarithm(glow())
	if err != nil {
		t.Fatal(err)
	}
	if lnL <= 0 {
		t.Fatalf("lnL=%g", lnL)
	}
}

func TestEffectiveDebyeMultiSpecies(t *testing.T) {
	m := MultiSpecies{
		ElectronTemperature: 20000,
		Species: []Species{
			{Density: 1e16, Charge: 1},
			{Density: 1e16, Charge: 1},
		},
	}
	ld, err := EffectiveDebye(m)
	if err != nil {
		t.Fatal(err)
	}
	single, err := DebyeLength(glow())
	if err != nil {
		t.Fatal(err)
	}
	if !(ld < single) {
		t.Fatalf("multi=%g single=%g", ld, single)
	}
}

func TestKnudsenCollisionlessGlow(t *testing.T) {
	k, err := Knudsen(glow())
	if err != nil {
		t.Fatal(err)
	}
	if k <= 0 {
		t.Fatalf("k=%g", k)
	}
}

func TestPlasmaParameterIdeal(t *testing.T) {
	ok, err := IdealPlasma(glow())
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected ideal")
	}
}
