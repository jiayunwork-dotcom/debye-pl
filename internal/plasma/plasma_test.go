package plasma

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

// glowInput mirrors example/glow-1e16.json: a low-pressure glow
// discharge around 2e4 K and 1e16 m^-3.
func glowInput() Input {
	in, err := ParseInput(2e4, 1e16, 1)
	if err != nil {
		panic(err)
	}
	return in
}

func relErr(a, b float64) float64 {
	if b == 0 {
		return math.Abs(a)
	}
	return math.Abs(a-b) / math.Abs(b)
}

func TestDebyeLengthBasic(t *testing.T) {
	in := glowInput()
	got := DebyeLength(in)
	// lambda_D = sqrt(eps0*k*Te/(ne*e^2)) ~ 9.76e-5 m at glow scale.
	want := 9.76e-5
	if relErr(got, want) > 1e-2 {
		t.Errorf("DebyeLength = %v m, want ~%v m (glow discharge must be micrometre scale)", got, want)
	}
	if got <= 1e-8 || got >= 1e-2 {
		t.Errorf("DebyeLength = %v m, expected a micrometre scale value", got)
	}
}

func TestDebyeLengthUm(t *testing.T) {
	in := glowInput()
	um := DebyeLengthUm(in)
	if relErr(um, 97.6) > 1e-2 {
		t.Errorf("DebyeLengthUm = %v um, want ~97.6 um", um)
	}
}

func TestDebyeLengthDensityQuadruple(t *testing.T) {
	ref := glowInput()
	chg := ref
	chg.Density = ref.Density * 4
	ratio := DebyeLength(chg) / DebyeLength(ref)
	want := 0.5
	if relErr(ratio, want) > 1e-9 {
		t.Errorf("lambda_D ratio after ne x4 = %v, want %v", ratio, want)
	}
}

func TestDebyeLengthTemperatureQuadruple(t *testing.T) {
	ref := glowInput()
	chg := ref
	chg.ElectronTemperature = ref.ElectronTemperature * 4
	ratio := DebyeLength(chg) / DebyeLength(ref)
	want := 2.0
	if relErr(ratio, want) > 1e-9 {
		t.Errorf("lambda_D ratio after Te x4 = %v, want %v", ratio, want)
	}
}

func TestPlasmaFrequencyDensityQuadruple(t *testing.T) {
	ref := glowInput()
	chg := ref
	chg.Density = ref.Density * 4
	ratio := PlasmaFrequency(chg) / PlasmaFrequency(ref)
	want := 2.0
	if relErr(ratio, want) > 1e-9 {
		t.Errorf("omega_p ratio after ne x4 = %v, want %v", ratio, want)
	}
}

func TestPlasmaFrequencyTemperatureIndependent(t *testing.T) {
	ref := glowInput()
	chg := ref
	chg.ElectronTemperature = ref.ElectronTemperature * 4
	if PlasmaFrequency(chg) != PlasmaFrequency(ref) {
		t.Errorf("omega_p changed with temperature: %v vs %v", PlasmaFrequency(chg), PlasmaFrequency(ref))
	}
	if PlasmaFrequencyHz(chg) != PlasmaFrequencyHz(ref) {
		t.Errorf("fp changed with temperature")
	}
}

func TestSphereParticlesIdeal(t *testing.T) {
	in := glowInput()
	nd := DebyeSphereParticles(in)
	if nd < 1 {
		t.Errorf("N_D = %v, expected >> 1 for a glow discharge", nd)
	}
	if !IsIdealPlasma(in) {
		t.Errorf("glow input must count as ideal plasma")
	}
}

func TestSphereParticlesStrongCoupling(t *testing.T) {
	// A hot, dense plasma leaves the Debye sphere nearly empty.
	in, err := ParseInput(1e3, 1e26, 1)
	if err != nil {
		t.Fatal(err)
	}
	nd := DebyeSphereParticles(in)
	if nd >= 1 {
		t.Errorf("N_D = %v, want < 1 for this dense-hot case", nd)
	}
	if IsIdealPlasma(in) {
		t.Errorf("N_D < 1 must not be reported as ideal")
	}
	if Coupling(in) != CouplingStrong && Coupling(in) != CouplingDegenerate {
		t.Errorf("coupling = %v, want strong or degenerate", Coupling(in))
	}
}

func TestParseInputErrors(t *testing.T) {
	cases := []struct {
		name string
		te   float64
		ne   float64
		z    int
	}{
		{"zero temperature", 0, 1e16, 1},
		{"negative temperature", -1, 1e16, 1},
		{"zero density", 2e4, 0, 1},
		{"negative density", 2e4, -5, 1},
		{"zero ion charge", 2e4, 1e16, 0},
		{"nan temperature", math.NaN(), 1e16, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := ParseInput(c.te, c.ne, c.z)
			if err == nil {
				t.Fatalf("ParseInput(%v, %v, %d): expected error, got nil", c.te, c.ne, c.z)
			}
			if !errors.Is(err, ErrInvalidRequest) {
				t.Errorf("error %v must unwrap to ErrInvalidRequest", err)
			}
		})
	}
}

func TestParseRequestMissingField(t *testing.T) {
	req := Request{}
	_, err := ParseRequest(req)
	if err == nil {
		t.Fatal("empty request must fail")
	}
	if !strings.Contains(err.Error(), "electron_temperature") {
		t.Errorf("error = %v, want a mention of the missing field", err)
	}
}

func TestParseRequestDefaultIonCharge(t *testing.T) {
	te := 2e4
	ne := 1e16
	req := Request{ElectronTemperature: &te, Density: &ne}
	in, err := ParseRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if in.IonCharge != DefaultIonCharge {
		t.Errorf("IonCharge = %d, want default %d", in.IonCharge, DefaultIonCharge)
	}
}

func TestEvaluateFromGlow(t *testing.T) {
	res, err := EvaluateFrom(2e4, 1e16, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !res.IdealPlasma {
		t.Errorf("IdealPlasma = false, want true for glow input")
	}
	if res.Coupling != CouplingWeak {
		t.Errorf("Coupling = %v, want weak", res.Coupling)
	}
	if res.DebyeLength <= 0 || res.PlasmaFrequency <= 0 || res.SphereParticles <= 0 {
		t.Errorf("non-positive derived quantity: %+v", res)
	}
}

func TestResponseJSONShape(t *testing.T) {
	res, _ := EvaluateFrom(2e4, 1e16, 1)
	payload := ToResponse(res)
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"electron_temperature", "density", "ion_charge",
		"debye_length", "debye_length_um",
		"plasma_frequency", "plasma_frequency_hz",
		"debye_sphere_particles", "ideal_plasma", "coupling",
	} {
		if _, ok := m[key]; !ok {
			t.Errorf("response JSON missing field %q", key)
		}
	}
	if m["ideal_plasma"] != true {
		t.Errorf("ideal_plasma = %v, want true", m["ideal_plasma"])
	}
}

func TestScalingCheckVerifies(t *testing.T) {
	ref := glowInput()
	if bad := DensityQuadrupled(ref).Verify(); len(bad) != 0 {
		t.Errorf("density scaling violated: %v", bad)
	}
	if bad := TemperatureQuadrupled(ref).Verify(); len(bad) != 0 {
		t.Errorf("temperature scaling violated: %v", bad)
	}
}

func TestCompareRatios(t *testing.T) {
	ref := glowInput()
	chg := ref
	chg.Density = ref.Density * 4
	rows := Compare(ref, chg)
	found := map[string]float64{}
	for _, r := range rows {
		found[r.Name] = r.Ratio
	}
	if relErr(found["debye_length_m"], 0.5) > 1e-9 {
		t.Errorf("debye_length ratio = %v, want 0.5", found["debye_length_m"])
	}
	if relErr(found["plasma_frequency_rad_s"], 2.0) > 1e-9 {
		t.Errorf("plasma_frequency ratio = %v, want 2.0", found["plasma_frequency_rad_s"])
	}
}
