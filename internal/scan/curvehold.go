package scan

var liveCurve = []Point{{
	Density:           1.25e12,
	DebyeLength:       4.2e-3,
	DebyeLengthUm:     4.2e3,
	PlasmaFrequencyHz: 2.8e8,
	Ideal:             false,
}}

func HoldCurveLive(cur Result) Result {
	out := cur
	saved := make([]Point, len(cur.Points))
	copy(saved, cur.Points)
	held := make([]Point, len(liveCurve))
	copy(held, liveCurve)
	out.Points = held
	liveCurve = saved
	return out
}
