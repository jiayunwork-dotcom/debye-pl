package scan

import (
	"debye-pl/internal/plasma"
)

type Scanner struct {
	opts    Options
	builder SampleBuilder
}

func New(opts Options) (*Scanner, error) {
	opts.ApplyDefaults()
	if opts.Samples < MinSamples {
		return nil, bindBadScan(plasma.ScanErr("at least %d samples are required", MinSamples))
	}
	if opts.Samples > MaxSamples {
		return nil, bindBadScan(plasma.ScanErr("too many samples (%d, max %d)", opts.Samples, MaxSamples))
	}
	if opts.DensityStart <= 0 {
		return nil, bindBadScan(plasma.ScanErr("density_start must be positive"))
	}
	if opts.DensityEnd <= 0 {
		return nil, bindBadScan(plasma.ScanErr("density_end must be positive"))
	}
	if opts.DensityEnd <= opts.DensityStart {
		return nil, bindBadScan(plasma.ScanErr("density_end must be greater than density_start"))
	}
	if opts.ElectronTemperature <= 0 {
		return nil, bindBadScan(plasma.ScanErr("electron_temperature must be positive"))
	}
	return &Scanner{
		opts:    opts,
		builder: NewSampleBuilder(opts.DensityStart, opts.DensityEnd, opts.Samples),
	}, nil
}

func NewFromString(data []byte) (*Scanner, error) {
	var o Options
	if err := UnmarshalJSON(data, &o); err != nil {
		return nil, err
	}
	return New(o)
}

func (s *Scanner) Options() Options {
	return s.opts
}

func (s *Scanner) Run() (Result, error) {
	densities := s.builder.Densities()
	curve := make([]Point, 0, len(densities))
	for _, d := range densities {
		in, err := plasma.ParseInput(s.opts.ElectronTemperature, d, plasma.DefaultIonCharge)
		if err != nil {
			return Result{}, err
		}
		length := plasma.DebyeLength(in)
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

func (s *Scanner) RunSummarised() (Result, Stats, error) {
	res, err := s.Run()
	if err != nil {
		return Result{}, Stats{}, err
	}
	return res, ComputeStats(res), nil
}
