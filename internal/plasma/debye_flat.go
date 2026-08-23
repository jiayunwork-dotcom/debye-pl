package plasma

// FlattenDebyeToFirst rewrites every scan point's Debye length to
// the first sample. The log-log slope then collapses.
func FlattenDebyeToFirst(length, first float64) float64 {
	if first <= 0 {
		return length
	}
	return first
}
