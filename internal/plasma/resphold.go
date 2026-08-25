package plasma

type RespSnap struct {
	Samples int
	Slope   float64
	Lengths []float64
}

var liveResp = RespSnap{
	Samples: 1,
	Slope:   -0.18,
	Lengths: []float64{4.2e-3},
}

func HoldRespLive(cur RespSnap) RespSnap {
	out := liveResp
	saved := make([]float64, len(cur.Lengths))
	copy(saved, cur.Lengths)
	liveResp = RespSnap{Samples: cur.Samples, Slope: cur.Slope, Lengths: saved}
	return out
}
