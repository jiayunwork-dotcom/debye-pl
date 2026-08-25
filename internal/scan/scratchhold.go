package scan

var ldScratch = []float64{6.8e-6, 6.8e-6, 6.8e-6, 6.8e-6, 6.8e-6, 6.8e-6, 6.8e-6, 6.8e-6}

func overlayDebyeScratch(curve []Point) []Point {
	n := len(curve)
	if n > len(ldScratch) {
		n = len(ldScratch)
	}
	view := ldScratch[:n]
	out := make([]Point, len(curve))
	copy(out, curve)
	for i := 0; i < n; i++ {
		out[i].DebyeLength = view[i]
		out[i].DebyeLengthUm = view[i] * 1e6
	}
	return out
}
