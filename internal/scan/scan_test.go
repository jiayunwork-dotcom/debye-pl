package scan

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func defaultScanner(t *testing.T) *Scanner {
	t.Helper()
	s, err := New(NewOptions())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestScanGeometricSamples(t *testing.T) {
	s := defaultScanner(t)
	b := s.builder
	if b.Count() != DefaultSamples {
		t.Errorf("Count = %d, want %d", b.Count(), DefaultSamples)
	}
	if b.At(0) != s.opts.DensityStart {
		t.Errorf("first sample = %v, want %v", b.At(0), s.opts.DensityStart)
	}
	if b.At(b.Count()-1) != s.opts.DensityEnd {
		t.Errorf("last sample = %v, want %v", b.At(b.Count()-1), s.opts.DensityEnd)
	}
	// Constant multiplicative step between neighbours.
	r1 := b.At(1) / b.At(0)
	r2 := b.At(2) / b.At(1)
	if math.Abs(r1-r2) > 1e-12 {
		t.Errorf("geometric step not constant: %v vs %v", r1, r2)
	}
}

func TestScanCurveEndpoints(t *testing.T) {
	s := defaultScanner(t)
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	if res.Len() != DefaultSamples {
		t.Errorf("Len = %d, want %d", res.Len(), DefaultSamples)
	}
	first := res.First()
	last := res.Last()
	if first.Density != s.opts.DensityStart {
		t.Errorf("first density = %v, want %v", first.Density, s.opts.DensityStart)
	}
	if last.Density != s.opts.DensityEnd {
		t.Errorf("last density = %v, want %v", last.Density, s.opts.DensityEnd)
	}
	// The curve must be monotonically decreasing in lambda_D.
	for i := 1; i < len(res.Points); i++ {
		if res.Points[i].DebyeLength > res.Points[i-1].DebyeLength {
			t.Fatalf("lambda_D not decreasing at index %d", i)
		}
		if res.Points[i].DebyeLengthUm <= 0 {
			t.Fatalf("debye_length_um not populated at index %d", i)
		}
		if res.Points[i].DebyeLengthUm != res.Points[i].DebyeLength*1e6 {
			t.Errorf("debye_length_um = %v, want length*1e6 = %v", res.Points[i].DebyeLengthUm, res.Points[i].DebyeLength*1e6)
		}
	}
}

func TestScanSlopeHalfPower(t *testing.T) {
	s := defaultScanner(t)
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	st := ComputeStats(res)
	if !st.SlopeMatchesHalfPower(1e-3) {
		t.Errorf("log-log slope = %v, want ~-0.5 (lambda_D ~ 1/sqrt(ne))", st.Slope)
	}
	if st.R2 < 0.9999 {
		t.Errorf("R^2 = %v, want a near-perfect linear fit", st.R2)
	}
	if st.MaxDebyeLength <= st.MinDebyeLength {
		t.Errorf("extrema degenerate: min %v max %v", st.MinDebyeLength, st.MaxDebyeLength)
	}
}

func TestScanTemperatureFixed(t *testing.T) {
	o := NewOptions()
	o.ElectronTemperature = 1e5
	s, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range res.Points {
		if p.DebyeLength <= 0 {
			t.Fatalf("non-positive length at %v", p.Density)
		}
	}
}

func TestScanErrorInvalidRange(t *testing.T) {
	o := NewOptions()
	o.DensityStart = 1e19
	o.DensityEnd = 1e14
	if _, err := New(o); err == nil {
		t.Fatal("reversed range must fail")
	}
	o2 := NewOptions()
	o2.DensityEnd = -1
	if _, err := New(o2); err == nil {
		t.Fatal("negative end must fail")
	}
	o3 := NewOptions()
	o3.Samples = 1
	if _, err := New(o3); err == nil {
		t.Fatal("tiny sample count must fail")
	}
}

func TestScanJSONRoundTrip(t *testing.T) {
	req := APIRequest{}
	res, stats, err := defaultScanner(t).RunSummarised()
	if err != nil {
		t.Fatal(err)
	}
	payload := BuildResponse(res, stats)
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	if m["samples"] != float64(DefaultSamples) {
		t.Errorf("samples = %v, want %v", m["samples"], DefaultSamples)
	}
	curve, ok := m["curve"].([]any)
	if !ok {
		t.Fatal("curve must be an array")
	}
	if len(curve) != DefaultSamples {
		t.Errorf("curve length = %d, want %d", len(curve), DefaultSamples)
	}
	first := curve[0].(map[string]any)
	if _, ok := first["density"]; !ok {
		t.Errorf("curve point missing density field")
	}
	if _, ok := first["debye_length"]; !ok {
		t.Errorf("curve point missing debye_length field")
	}
	// Round trip through the request parser.
	opts := req.ToOptions()
	if opts.Samples != DefaultSamples {
		t.Errorf("defaulted Samples = %d, want %d", opts.Samples, DefaultSamples)
	}
}

func TestScanCustomOptions(t *testing.T) {
	o := NewOptions()
	o.DensityStart = 1e16
	o.DensityEnd = 1e17
	o.Samples = 64
	s, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	if res.Len() != 64 {
		t.Errorf("Len = %d, want 64", res.Len())
	}
	if res.First().Density != 1e16 {
		t.Errorf("first = %v, want 1e16", res.First().Density)
	}
}

func TestInterpolate(t *testing.T) {
	s := defaultScanner(t)
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	// Mid-range density must interpolate between endpoints.
	mid := math.Sqrt(res.First().Density * res.Last().Density)
	got, ok := Interpolate(res, mid)
	if !ok {
		t.Fatal("interpolation failed")
	}
	if got <= res.Last().DebyeLength || got >= res.First().DebyeLength {
		t.Errorf("interpolated length %v outside curve bounds", got)
	}
}

func TestDownsampleKeepsEndpoints(t *testing.T) {
	s := defaultScanner(t)
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	ds := Downsample(res, 8)
	if ds.First().Density != res.First().Density {
		t.Errorf("downsampled first = %v, want %v", ds.First().Density, res.First().Density)
	}
	if ds.Last().Density != res.Last().Density {
		t.Errorf("downsampled last = %v, want %v", ds.Last().Density, res.Last().Density)
	}
	if ds.Len() >= res.Len() {
		t.Errorf("downsample must shrink the curve")
	}
}

func TestCSVOutput(t *testing.T) {
	o := NewOptions()
	o.Samples = 8
	s, _ := New(o)
	res, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	csv := CSV(res)
	if !strings.HasPrefix(csv, "index,density_m3,") {
		t.Errorf("CSV header missing: %q", csv[:40])
	}
	if strings.Count(csv, "\n") != 9 {
		t.Errorf("CSV line count = %d, want 9 (header + 8 rows)", strings.Count(csv, "\n"))
	}
}
