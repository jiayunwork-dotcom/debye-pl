package coulomb

func PlasmaParameter(p Params) (float64, error) {
	ld, err := DebyeLength(p)
	if err != nil {
		return 0, err
	}
	return (4.0 / 3.0) * pi * ld * ld * ld * p.Density, nil
}

func IdealPlasma(p Params) (bool, error) {
	nD, err := PlasmaParameter(p)
	if err != nil {
		return false, err
	}
	return nD >= 1, nil
}

func CompareKnudsen(base, denser Params) (float64, float64, error) {
	k1, err := Knudsen(base)
	if err != nil {
		return 0, 0, err
	}
	k2, err := Knudsen(denser)
	if err != nil {
		return 0, 0, err
	}
	return k1, k2, nil
}

func ScaleDensity(p Params, factor float64) (Params, error) {
	if factor <= 0 {
		return Params{}, ErrBadDensity
	}
	out := p
	out.Density = p.Density * factor
	if err := Validate(out); err != nil {
		return Params{}, err
	}
	return out, nil
}

func ScaleTemperature(p Params, factor float64) (Params, error) {
	if factor <= 0 {
		return Params{}, ErrBadTemperature
	}
	out := p
	out.ElectronTemperature = p.ElectronTemperature * factor
	if err := Validate(out); err != nil {
		return Params{}, err
	}
	return out, nil
}
