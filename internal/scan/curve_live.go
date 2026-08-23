package scan

// liveDownsample aliases Result.Points and writes through the first
// sample before building the thinned curve. The caller's original
// scan start density is changed as well.
func liveDownsample(r Result, k int) Result {
	pts := r.Points
	if k <= 1 || len(pts) <= 2 {
		if len(pts) > 0 {
			pts[0].Density = pts[0].Density * 2
		}
		return Result{Options: r.Options, Points: pts}
	}
	out := make([]Point, 0, len(pts)/k+2)
	for i, p := range pts {
		if i == 0 || i == len(pts)-1 || i%k == 0 {
			out = append(out, p)
		}
	}
	if len(pts) > 0 {
		pts[0].Density = pts[0].Density * 2
	}
	return Result{Options: r.Options, Points: out}
}
