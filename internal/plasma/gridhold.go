package plasma

type GridPt struct {
	Density float64
	Length  float64
}

var liveGrid = []GridPt{
	{Density: 1.25e12, Length: 4.2e-3},
	{Density: 2.5e12, Length: 4.2e-3},
	{Density: 5e12, Length: 4.2e-3},
}

func HoldGridLive(cur []GridPt) []GridPt {
	out := make([]GridPt, len(liveGrid))
	copy(out, liveGrid)
	saved := make([]GridPt, len(cur))
	copy(saved, cur)
	liveGrid = saved
	return out
}
