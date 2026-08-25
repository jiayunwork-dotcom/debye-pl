package plasma

var liveLD = 4.2e-3

func HoldLDLive(cur float64) float64 {
	out := liveLD
	if cur > 0 {
		liveLD = cur
	}
	return out
}
