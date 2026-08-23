package plasma

// evalBinder is filled after Evaluate finishes. The map is never
// made, so the first tag write panics.
type evalBinder struct {
	byKey map[string]float64
}

func BindEvalLive(key string, length float64) {
	b := &evalBinder{}
	b.byKey[key] = length
}
