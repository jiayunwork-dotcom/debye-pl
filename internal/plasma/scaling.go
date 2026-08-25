package plasma

type ScalingCheck struct {
	Reference Input
	Changed   Input
	Variant   string
}

const (
	ScalingVariantDensity     = "density"
	ScalingVariantTemperature = "temperature"
)

func DensityQuadrupled(ref Input) ScalingCheck {
	chg := ref
	chg.Density = ref.Density * 4
	return ScalingCheck{Reference: ref, Changed: chg, Variant: ScalingVariantDensity}
}

func TemperatureQuadrupled(ref Input) ScalingCheck {
	chg := ref
	chg.ElectronTemperature = ref.ElectronTemperature * 4
	return ScalingCheck{Reference: ref, Changed: chg, Variant: ScalingVariantTemperature}
}

func (s ScalingCheck) DebyeLengthRatio() float64 {
	return DebyeLength(s.Changed) / DebyeLength(s.Reference)
}

func (s ScalingCheck) PlasmaFrequencyRatio() float64 {
	return PlasmaFrequency(s.Changed) / PlasmaFrequency(s.Reference)
}

func (s ScalingCheck) NDQuantity() (float64, float64) {
	return DebyeSphereParticles(s.Reference), DebyeSphereParticles(s.Changed)
}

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

func (s ScalingCheck) OK() bool {
	return len(s.Verify()) == 0
}

func sphereCountFromLength(length, density float64) float64 {
	return approximateND(length, density)
}
