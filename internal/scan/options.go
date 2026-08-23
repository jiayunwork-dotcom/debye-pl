package scan

// Options control a density sweep. All fields are exported so the
// JSON layer can decode them directly; ApplyDefaults fills anything
// left at zero.
type Options struct {
	// DensityStart is the lowest density sampled, in m^-3.
	DensityStart float64 `json:"density_start"`

	// DensityEnd is the highest density sampled, in m^-3.
	DensityEnd float64 `json:"density_end"`

	// ElectronTemperature in kelvin, held fixed across the sweep.
	ElectronTemperature float64 `json:"electron_temperature"`

	// Samples is the number of curve points. Zero picks the default
	// of 2^11.
	Samples int `json:"samples"`
}

// DefaultSamples is the curve resolution when the caller does not
// ask for a specific number. Written as 2^11 to keep the README and
// the code free of a magic literal.
const DefaultSamples = 1 << 11

// DefaultDensityStart is the lower bound of the default sweep.
const DefaultDensityStart = 1e14

// DefaultDensityEnd is the upper bound of the default sweep.
const DefaultDensityEnd = 1e19

// DefaultElectronTemperature is the temperature used when the request
// omits it.
const DefaultElectronTemperature = 2e4

// MinSamples is the smallest curve resolution accepted.
const MinSamples = 4

// MaxSamples guards against pathological allocations.
const MaxSamples = 1 << 15

// ApplyDefaults fills zero-valued fields with the package defaults.
// Explicitly negative values are left untouched so New can reject
// them instead of silently treating them as "unset".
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

// NewOptions returns a fully defaulted options set.
func NewOptions() Options {
	o := Options{}
	o.ApplyDefaults()
	return o
}
