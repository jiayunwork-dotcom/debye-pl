package scan

import (
	"debye-pl/internal/plasma"
)

// HeadLine renders the one-line description of the sweep, shared by
// the CLI report and the API summary.
func HeadLine(o Options) string {
	return plasma.DescribeScanHead(o.DensityStart, o.DensityEnd, o.Samples, o.ElectronTemperature)
}

// TextReport renders the sweep as a compact table: sample index,
// density, Debye length in micrometres and the cyclic frequency. The
// last line carries the log-log slope.
func TextReport(r Result, st Stats) string {
	out := HeadLine(r.Options) + "\n"
	out += "  #       ne(m^-3)      lambda_D(um)     fp(Hz)      ideal\n"
	for i, p := range r.Points {
		mark := "yes"
		if !p.Ideal {
			mark = "no"
		}
		out += "  " + plasma.Sci(float64(i), 0) + "  " +
			plasma.Sci(p.Density, 3) + "  " +
			plasma.Sci(p.DebyeLengthUm, 5) + "  " +
			plasma.Sci(p.PlasmaFrequencyHz, 5) + "  " +
			mark + "\n"
	}
	out += StatsLine(st) + "\n"
	return out
}

// StatsLine renders the fitted slope line.
func StatsLine(st Stats) string {
	return "  log-log slope of lambda_D vs ne: " + plasma.Sci(st.Slope, 4) +
		" (expected -0.5), R^2=" + plasma.Sci(st.R2, 4)
}

// CSV renders the sweep as comma separated values with a header row.
func CSV(r Result) string {
	out := "index,density_m3,debye_length_m,debye_length_um,plasma_frequency_hz,ideal\n"
	for i, p := range r.Points {
		ideal := "0"
		if p.Ideal {
			ideal = "1"
		}
		out += plasma.Sci(float64(i), 0) + "," +
			plasma.Sci(p.Density, 6) + "," +
			plasma.Sci(p.DebyeLength, 6) + "," +
			plasma.Sci(p.DebyeLengthUm, 6) + "," +
			plasma.Sci(p.PlasmaFrequencyHz, 6) + "," +
			ideal + "\n"
	}
	return out
}

// Summary renders the headline plus statistics only, without the
// per-point table.
func Summary(r Result, st Stats) string {
	return HeadLine(r.Options) + "\n" +
		"  points: " + plasma.Sci(float64(r.Len()), 0) + ", ideal: " +
		plasma.Sci(float64(st.IdealCount), 0) + ", strong coupling: " +
		plasma.Sci(float64(st.StrongCount), 0) + "\n" +
		StatsLine(st) + "\n"
}
