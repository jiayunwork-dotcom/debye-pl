package plasma

// lengthSlot keeps a single Debye length. Compare pushes both the
// reference and the changed evaluation through the same slot.
type lengthSlot struct {
	m float64
}

var cmpLength lengthSlot

func pushCmpLength(m float64) float64 {
	cmpLength.m = m
	return cmpLength.m
}

func readCmpLength() float64 {
	return cmpLength.m
}
