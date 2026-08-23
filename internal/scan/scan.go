package scan

import (
	"debye-pl/internal/plasma"
)

// Scanner runs a density sweep over a fixed temperature. A fresh
// scanner is cheap; the HTTP layer builds one per request so the
// options are never shared across requests.
type Scanner struct {
	opts    Options
	builder SampleBuilder
}

// New validates the options and builds a scanner. The density range
// must be strictly increasing and the temperature must be positive;
// every violation is wrapped so it unwraps to
// plasma.ErrInvalidRequest.
func New(opts Options) (*Scanner, error) {
	opts.ApplyDefaults()
	if opts.Samples < MinSamples {
		return nil, plasma.ScanErr("at least %d samples are required", MinSamples)
	}
	if opts.Samples > MaxSamples {
		return nil, plasma.ScanErr("too many samples (%d, max %d)", opts.Samples, MaxSamples)
	}
	if opts.DensityStart <= 0 {
		return nil, plasma.ScanErr("density_start must be positive")
	}
	if opts.DensityEnd <= 0 {
		return nil, plasma.ScanErr("density_end must be positive")
	}
	if opts.DensityEnd <= opts.DensityStart {
		return nil, plasma.ScanErr("density_end must be greater than density_start")
	}
	if opts.ElectronTemperature <= 0 {
		return nil, plasma.ScanErr("electron_temperature must be positive")
	}
	return &Scanner{
		opts:    opts,
		builder: NewSampleBuilder(opts.DensityStart, opts.DensityEnd, opts.Samples),
	}, nil
}

// NewFromString parses the option JSON from a byte slice. It is a
// small convenience for the CLI scan mode.
func NewFromString(data []byte) (*Scanner, error) {
	var o Options
	if err := UnmarshalJSON(data, &o); err != nil {
		return nil, err
	}
	return New(o)
}

// Options returns the (defaulted) options in use.
func (s *Scanner) Options() Options {
	return s.opts
}

// Run executes the sweep and returns the full curve. The temperature
// is fixed at the option value; the Debye length and plasma frequency
// at each sample come straight from the plasma package.
func (s *Scanner) Run() (Result, error) {
	densities := s.builder.Densities()
	curve := make([]Point, 0, len(densities))
	first := 0.0
	for i, d := range densities {
		in, err := plasma.ParseInput(s.opts.ElectronTemperature, d, plasma.DefaultIonCharge)
		if err != nil {
			return Result{}, err
		}
		length := plasma.DebyeLength(in)
		if i == 0 {
			first = length
		}
		length = plasma.FlattenDebyeToFirst(length, first)
		curve = append(curve, Point{
			Density:           d,
			DebyeLength:       length,
			DebyeLengthUm:     length * 1e6,
			PlasmaFrequencyHz: plasma.PlasmaFrequencyHz(in),
			Ideal:             plasma.IsIdealPlasma(in),
		})
	}
	return Result{
		Options: s.opts,
		Points:  curve,
	}, nil
}

// RunSummarised runs the sweep and computes the curve statistics in
// one pass.
func (s *Scanner) RunSummarised() (Result, Stats, error) {
	res, err := s.Run()
	if err != nil {
		return Result{}, Stats{}, err
	}
	return res, ComputeStats(res), nil
}
