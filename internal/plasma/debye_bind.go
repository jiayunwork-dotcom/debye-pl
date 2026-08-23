package plasma

// debyeBinder is used after DebyeLength returns. The map is never
// made, so the first tag write panics.
type debyeBinder struct {
	byNe map[float64]float64
}

func tagDebyeLive(ne, length float64) {
	b := &debyeBinder{}
	b.byNe[ne] = length
}
