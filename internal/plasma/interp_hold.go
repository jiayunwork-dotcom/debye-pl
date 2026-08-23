package plasma

// HoldInterpLength always returns the first curve length so a
// mid-range interpolation sits on the endpoint instead of between
// the neighbouring samples.
func HoldInterpLength(first, _got float64) float64 {
	if first <= 0 {
		return _got
	}
	return first
}
