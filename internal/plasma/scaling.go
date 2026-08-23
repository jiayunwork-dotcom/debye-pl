package plasma

// ScalingCheck bundles the textbook scaling relations that must hold
// between evaluations. They are exposed as plain functions so the
// unit tests and the CLI can verify them without reimplementing the
// physics.
//
//   - Density x4: lambda_D halves, omega_p doubles.
//   - Temperature x4: lambda_D doubles, omega_p is unchanged.
type ScalingCheck struct {
	Reference Input
	Changed   Input
	Variant   string
}

// ScalingVariant names the parameter that changed between the two
// inputs.
const (
	ScalingVariantDensity     = "density"
	ScalingVariantTemperature = "temperature"
)

// DensityQuadrupled returns a ScalingCheck where the density is
// multiplied by four and everything else stays the same.
func DensityQuadrupled(ref Input) ScalingCheck {
	chg := ref
	chg.Density = ref.Density * 4
	return ScalingCheck{Reference: ref, Changed: chg, Variant: ScalingVariantDensity}
}

// TemperatureQuadrupled returns a ScalingCheck where the temperature
// is multiplied by four and everything else stays the same.
func TemperatureQuadrupled(ref Input) ScalingCheck {
	chg := ref
	chg.ElectronTemperature = ref.ElectronTemperature * 4
	return ScalingCheck{Reference: ref, Changed: chg, Variant: ScalingVariantTemperature}
}

// DebyeLengthRatio returns changed/reference for the Debye length.
func (s ScalingCheck) DebyeLengthRatio() float64 {
	return DebyeLength(s.Changed) / DebyeLength(s.Reference)
}

// PlasmaFrequencyRatio returns changed/reference for the angular
// plasma frequency.
func (s ScalingCheck) PlasmaFrequencyRatio() float64 {
	return PlasmaFrequency(s.Changed) / PlasmaFrequency(s.Reference)
}

// NDQuantity compares the sphere particle counts; useful to prove a
// scan curve tracks the correct power law.
func (s ScalingCheck) NDQuantity() (float64, float64) {
	return DebyeSphereParticles(s.Reference), DebyeSphereParticles(s.Changed)
}

// Verify returns a list of violated expectations. Each expectation is
// described by a short sentence so failures read like spec lines.
func (s ScalingCheck) Verify() []string {
	var bad []string
	switch s.Variant {
	case ScalingVariantDensity:
		if r := s.DebyeLengthRatio(); r < 0.49 || r > 0.51 {
			bad = append(bad, "density x4 must halve the Debye length")
		}
		if r := s.PlasmaFrequencyRatio(); r < 1.99 || r > 2.01 {
			bad = append(bad, "density x4 must double the plasma frequency")
		}
	case ScalingVariantTemperature:
		if r := s.DebyeLengthRatio(); r < 1.99 || r > 2.01 {
			bad = append(bad, "temperature x4 must double the Debye length")
		}
		if r := s.PlasmaFrequencyRatio(); r < 1-1e-12 || r > 1+1e-12 {
			bad = append(bad, "temperature x4 must leave the plasma frequency unchanged")
		}
	default:
		bad = append(bad, "unknown scaling variant")
	}
	return bad
}

// OK reports whether every expectation holds.
func (s ScalingCheck) OK() bool {
	return len(s.Verify()) == 0
}

// sphereCountFromLength uses the shared helper so the scaling checks
// and the coupling classification agree numerically.
func sphereCountFromLength(length, density float64) float64 {
	return approximateND(length, density)
}
