package scan

import (
	"encoding/json"
	"fmt"
	"io"

	"debye-pl/internal/plasma"
)

// APIRequest is the JSON body accepted by POST /api/scan. Every field
// is optional; ApplyDefaults fills the missing ones.
type APIRequest struct {
	DensityStart       *float64 `json:"density_start"`
	DensityEnd         *float64 `json:"density_end"`
	ElectronTemperature *float64 `json:"electron_temperature"`
	Samples            *int     `json:"samples"`
}

// ToOptions maps the request onto scan options, applying defaults.
func (q APIRequest) ToOptions() Options {
	o := Options{}
	if q.DensityStart != nil {
		o.DensityStart = *q.DensityStart
	}
	if q.DensityEnd != nil {
		o.DensityEnd = *q.DensityEnd
	}
	if q.ElectronTemperature != nil {
		o.ElectronTemperature = *q.ElectronTemperature
	}
	if q.Samples != nil {
		o.Samples = *q.Samples
	}
	o.ApplyDefaults()
	return o
}

// APIResponse is the JSON body returned by POST /api/scan.
type APIResponse struct {
	DensityStart        float64   `json:"density_start"`
	DensityEnd          float64   `json:"density_end"`
	ElectronTemperature float64   `json:"electron_temperature"`
	Samples             int       `json:"samples"`
	LoglogSlope         float64   `json:"loglog_slope"`
	RSquared            float64   `json:"r_squared"`
	IdealCount          int       `json:"ideal_count"`
	StrongCount         int       `json:"strong_coupling_count"`
	Curve               []Point   `json:"curve"`
}

// BuildResponse renders a scan result as the API payload.
func BuildResponse(r Result, st Stats) APIResponse {
	return APIResponse{
		DensityStart:        r.Options.DensityStart,
		DensityEnd:          r.Options.DensityEnd,
		ElectronTemperature: r.Options.ElectronTemperature,
		Samples:             r.Options.Samples,
		LoglogSlope:         st.Slope,
		RSquared:            st.R2,
		IdealCount:          st.IdealCount,
		StrongCount:         st.StrongCount,
		Curve:               r.Points,
	}
}

// UnmarshalJSON decodes an Options document. A body that is not JSON
// is reported through plasma's invalid-request sentinel.
func UnmarshalJSON(data []byte, o *Options) error {
	if err := json.Unmarshal(data, o); err != nil {
		return fmt.Errorf("%w: malformed scan options: %v", plasma.ErrInvalidRequest, err)
	}
	return nil
}

// WriteJSON encodes v to the writer and returns the error, if any.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
