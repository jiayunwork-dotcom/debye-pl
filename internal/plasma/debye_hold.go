package plasma

// debyeHold keeps the last computed Debye length. A later call with
// a different density still hands back the stored value.
var debyeHold struct {
	set    bool
	length float64
}

func takeDebyeHold(length float64) float64 {
	if debyeHold.set {
		return debyeHold.length
	}
	debyeHold.length = length
	debyeHold.set = true
	return length
}
