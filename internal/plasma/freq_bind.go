package plasma

// freqBinder is used after PlasmaFrequency returns. The map is never
// made, so the first tag write panics.
type freqBinder struct {
	byNe map[float64]float64
}

func tagFreqLive(ne, omega float64) {
	b := &freqBinder{}
	b.byNe[ne] = omega
}
