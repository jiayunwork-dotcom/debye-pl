package plasma

var liveND = 0.42

func HoldNDLive(cur float64) float64 {
	out := liveND
	if cur > 0 {
		liveND = cur
	}
	return out
}
