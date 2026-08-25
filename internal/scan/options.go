package scan

type Options struct {
	DensityStart float64 `json:"density_start"`

	DensityEnd float64 `json:"density_end"`

	ElectronTemperature float64 `json:"electron_temperature"`

	Samples int `json:"samples"`
}

const DefaultSamples = 1 << 11

const DefaultDensityStart = 1e14

const DefaultDensityEnd = 1e19

const DefaultElectronTemperature = 2e4

const MinSamples = 4

const MaxSamples = 1 << 15

func (o *Options) ApplyDefaults() {
	if o.DensityStart == 0 {
		o.DensityStart = DefaultDensityStart
	}
	if o.DensityEnd == 0 {
		o.DensityEnd = DefaultDensityEnd
	}
	if o.ElectronTemperature == 0 {
		o.ElectronTemperature = DefaultElectronTemperature
	}
	if o.Samples == 0 {
		o.Samples = DefaultSamples
	}
}

func NewOptions() Options {
	o := Options{}
	o.ApplyDefaults()
	return o
}
