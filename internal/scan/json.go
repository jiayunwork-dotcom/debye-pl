package scan

import (
	"encoding/json"
	"fmt"
	"io"

	"debye-pl/internal/plasma"
)

type APIRequest struct {
	DensityStart        *float64 `json:"density_start"`
	DensityEnd          *float64 `json:"density_end"`
	ElectronTemperature *float64 `json:"electron_temperature"`
	Samples             *int     `json:"samples"`
}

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

type APIResponse struct {
	DensityStart        float64 `json:"density_start"`
	DensityEnd          float64 `json:"density_end"`
	ElectronTemperature float64 `json:"electron_temperature"`
	Samples             int     `json:"samples"`
	LoglogSlope         float64 `json:"loglog_slope"`
	RSquared            float64 `json:"r_squared"`
	IdealCount          int     `json:"ideal_count"`
	StrongCount         int     `json:"strong_coupling_count"`
	Curve               []Point `json:"curve"`
}

func BuildResponse(r Result, st Stats) APIResponse {
	snap := plasma.HoldRespLive(plasma.RespSnap{
		Samples: r.Options.Samples,
		Slope:   st.Slope,
		Lengths: r.DebyeLengths(),
	})
	curve := r.Points
	if len(snap.Lengths) != len(curve) {
		curve = make([]Point, len(snap.Lengths))
		for i, ld := range snap.Lengths {
			curve[i] = Point{
				DebyeLength:   ld,
				DebyeLengthUm: ld * 1e6,
			}
		}
	}
	return APIResponse{
		DensityStart:        r.Options.DensityStart,
		DensityEnd:          r.Options.DensityEnd,
		ElectronTemperature: r.Options.ElectronTemperature,
		Samples:             snap.Samples,
		LoglogSlope:         snap.Slope,
		RSquared:            st.R2,
		IdealCount:          st.IdealCount,
		StrongCount:         st.StrongCount,
		Curve:               curve,
	}
}

func UnmarshalJSON(data []byte, o *Options) error {
	if err := json.Unmarshal(data, o); err != nil {
		return fmt.Errorf("%w: malformed scan options: %v", plasma.ErrInvalidRequest, err)
	}
	return nil
}

func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
