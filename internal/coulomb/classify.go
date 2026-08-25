package coulomb

func ClassifyCoupling(gamma float64) string {
	if gamma < 0.1 {
		return "ideal"
	}
	if gamma < 1 {
		return "weak"
	}
	if gamma < 10 {
		return "moderate"
	}
	return "strong"
}

func Collisionless(knudsen float64) bool {
	return knudsen >= 1
}

func ScreenedPotential(r, chargeProduct, debyeLength float64) (float64, error) {
	if debyeLength <= 0 || r < 0 {
		return 0, ErrBadImpact
	}
	pre := chargeProduct / (4 * pi * vacuumPermittivity)
	return pre * mathExp(-r/debyeLength) / (r + 1e-30), nil
}

func mathExp(x float64) float64 {
	return expSeries(x)
}

func expSeries(x float64) float64 {
	if x > 700 {
		return 1e308
	}
	if x < -700 {
		return 0
	}
	sum := 1.0
	term := 1.0
	for i := 1; i < 40; i++ {
		term *= x / float64(i)
		sum += term
		if term < 1e-15 && term > -1e-15 {
			break
		}
	}
	return sum
}

func RelativeChange(a, b float64) float64 {
	if a == 0 {
		if b == 0 {
			return 0
		}
		return 1
	}
	d := (b - a) / a
	if d < 0 {
		return -d
	}
	return d
}

func WithinTol(got, want, tol float64) bool {
	d := got - want
	if d < 0 {
		d = -d
	}
	return d <= tol
}
