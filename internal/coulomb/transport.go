package coulomb

import (
	"fmt"
	"math"
)

var (
	ErrBadTemperature = fmt.Errorf("coulomb: temperature must be positive")
	ErrBadDensity     = fmt.Errorf("coulomb: density must be positive")
	ErrBadCharge      = fmt.Errorf("coulomb: ion charge must be >= 1")
	ErrBadImpact      = fmt.Errorf("coulomb: impact parameter invalid")
)

const (
	vacuumPermittivity = 8.8541878128e-12
	boltzmann          = 1.380649e-23
	elementaryCharge   = 1.602176634e-19
	electronMass       = 9.1093837015e-31
	pi                 = 3.141592653589793
)

type Params struct {
	ElectronTemperature float64
	Density             float64
	IonCharge           int
}

func Validate(p Params) error {
	if !(p.ElectronTemperature > 0) || math.IsInf(p.ElectronTemperature, 0) || math.IsNaN(p.ElectronTemperature) {
		return ErrBadTemperature
	}
	if !(p.Density > 0) || math.IsInf(p.Density, 0) || math.IsNaN(p.Density) {
		return ErrBadDensity
	}
	if p.IonCharge < 1 {
		return ErrBadCharge
	}
	return nil
}

func DebyeLength(p Params) (float64, error) {
	if err := Validate(p); err != nil {
		return 0, err
	}
	top := vacuumPermittivity * boltzmann * p.ElectronTemperature
	bottom := p.Density * elementaryCharge * elementaryCharge
	return math.Sqrt(top / bottom), nil
}

func ThermalVelocity(p Params) (float64, error) {
	if err := Validate(p); err != nil {
		return 0, err
	}
	return math.Sqrt(boltzmann * p.ElectronTemperature / electronMass), nil
}

func LandauLength(p Params) (float64, error) {
	if err := Validate(p); err != nil {
		return 0, err
	}
	return (float64(p.IonCharge) * elementaryCharge * elementaryCharge) /
		(4 * pi * vacuumPermittivity * boltzmann * p.ElectronTemperature), nil
}

func CoulombLogarithm(p Params) (float64, error) {
	ld, err := DebyeLength(p)
	if err != nil {
		return 0, err
	}
	b0, err := LandauLength(p)
	if err != nil {
		return 0, err
	}
	if b0 <= 0 || ld <= b0 {
		return 0, ErrBadImpact
	}
	return math.Log(ld / b0), nil
}

func ElectronIonCollisionFreq(p Params) (float64, error) {
	lnL, err := CoulombLogarithm(p)
	if err != nil {
		return 0, err
	}
	vth, err := ThermalVelocity(p)
	if err != nil {
		return 0, err
	}
	b0, err := LandauLength(p)
	if err != nil {
		return 0, err
	}
	sigma := pi * b0 * b0 * lnL
	return p.Density * sigma * vth, nil
}

func MeanFreePath(p Params) (float64, error) {
	nu, err := ElectronIonCollisionFreq(p)
	if err != nil {
		return 0, err
	}
	vth, err := ThermalVelocity(p)
	if err != nil {
		return 0, err
	}
	if nu <= 0 {
		return 0, ErrBadImpact
	}
	return vth / nu, nil
}

func Knudsen(p Params) (float64, error) {
	mfp, err := MeanFreePath(p)
	if err != nil {
		return 0, err
	}
	ld, err := DebyeLength(p)
	if err != nil {
		return 0, err
	}
	return mfp / ld, nil
}

func CouplingParameter(p Params) (float64, error) {
	if err := Validate(p); err != nil {
		return 0, err
	}
	a := math.Pow(3/(4*pi*p.Density), 1.0/3.0)
	return (float64(p.IonCharge) * float64(p.IonCharge) * elementaryCharge * elementaryCharge) /
		(4 * pi * vacuumPermittivity * a * boltzmann * p.ElectronTemperature), nil
}

type MultiSpecies struct {
	ElectronTemperature float64
	Species             []Species
}

type Species struct {
	Density float64
	Charge  int
}

func EffectiveDebye(m MultiSpecies) (float64, error) {
	if !(m.ElectronTemperature > 0) {
		return 0, ErrBadTemperature
	}
	if len(m.Species) == 0 {
		return 0, ErrBadDensity
	}
	var sum float64
	for _, s := range m.Species {
		if s.Density <= 0 || s.Charge < 1 {
			return 0, ErrBadDensity
		}
		z2 := float64(s.Charge * s.Charge)
		sum += s.Density * z2
	}
	top := vacuumPermittivity * boltzmann * m.ElectronTemperature
	bottom := sum * elementaryCharge * elementaryCharge
	return math.Sqrt(top / bottom), nil
}

func DensityQuadrupleHalvesDebye(p Params) (float64, float64, error) {
	ld, err := DebyeLength(p)
	if err != nil {
		return 0, 0, err
	}
	p2 := p
	p2.Density = p.Density * 4
	ld2, err := DebyeLength(p2)
	if err != nil {
		return 0, 0, err
	}
	return ld, ld2, nil
}

func TemperatureQuadrupleDoublesDebye(p Params) (float64, float64, error) {
	ld, err := DebyeLength(p)
	if err != nil {
		return 0, 0, err
	}
	p2 := p
	p2.ElectronTemperature = p.ElectronTemperature * 4
	ld2, err := DebyeLength(p2)
	if err != nil {
		return 0, 0, err
	}
	return ld, ld2, nil
}
