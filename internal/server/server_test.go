package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testServer builds a server wired to the real web assets and a
// canned example payload.
func testServer(t *testing.T) *Server {
	t.Helper()
	s := New(http.Dir("../../web"), []byte(`{
  "electron_temperature": 20000,
  "density": 1e16,
  "ion_charge": 1
}`))
	return s
}

func do(t *testing.T, s *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rd *strings.Reader
	if body == "" {
		rd = strings.NewReader("")
	} else {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rd)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
}

func TestServerDebyeAPI(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodPost, "/api/debye", `{"electron_temperature":20000,"density":1e16,"ion_charge":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var m map[string]any
	decode(t, rec, &m)
	if m["ideal_plasma"] != true {
		t.Errorf("ideal_plasma = %v, want true", m["ideal_plasma"])
	}
	if _, ok := m["debye_length"]; !ok {
		t.Errorf("response missing debye_length")
	}
	um, ok := m["debye_length_um"].(float64)
	if !ok {
		t.Fatal("debye_length_um missing")
	}
	if um < 90 || um > 110 {
		t.Errorf("debye_length_um = %v, want ~97.6 (micrometre scale)", um)
	}
}

func TestServerDebyeInvalidInput(t *testing.T) {
	s := testServer(t)
	cases := []string{
		`{}`,
		`{"electron_temperature":0,"density":1e16}`,
		`{"electron_temperature":20000,"density":-3}`,
		`{"electron_temperature":20000}`,
		`not json`,
	}
	for _, body := range cases {
		rec := do(t, s, http.MethodPost, "/api/debye", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want 400", body, rec.Code)
		}
		var m map[string]any
		decode(t, rec, &m)
		if m["error"] == "" {
			t.Errorf("body %q: error field empty", body)
		}
	}
}

func TestServerScanAPI(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodPost, "/api/scan", `{"density_start":1e14,"density_end":1e18,"samples":64,"electron_temperature":20000}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var m map[string]any
	decode(t, rec, &m)
	slope, ok := m["loglog_slope"].(float64)
	if !ok {
		t.Fatal("loglog_slope missing")
	}
	if slope < -0.51 || slope > -0.49 {
		t.Errorf("loglog_slope = %v, want ~-0.5", slope)
	}
	curve, ok := m["curve"].([]any)
	if !ok {
		t.Fatal("curve missing")
	}
	if len(curve) != 64 {
		t.Errorf("curve length = %d, want 64", len(curve))
	}
}

func TestServerScanInvalidInput(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodPost, "/api/scan", `{"density_start":1e18,"density_end":1e14}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("reversed scan range: status = %d, want 400", rec.Code)
	}
	var m map[string]any
	decode(t, rec, &m)
	if m["error"] == "" {
		t.Errorf("error field empty")
	}
}

func TestServerMethodNotAllowed(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodGet, "/api/debye", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/debye status = %d, want 405", rec.Code)
	}
}

func TestServerExample(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodGet, "/api/example", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var m map[string]any
	decode(t, rec, &m)
	if m["density"] != 1e16 {
		t.Errorf("example density = %v, want 1e16", m["density"])
	}
}

func TestServerHealth(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var m map[string]any
	decode(t, rec, &m)
	if m["status"] != "ok" {
		t.Errorf("health status = %v, want ok", m["status"])
	}
}

func TestServerStaticIndex(t *testing.T) {
	s := testServer(t)
	rec := do(t, s, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("index status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<html") {
		t.Errorf("index must be HTML")
	}
}

func TestServerScanBodyTooLarge(t *testing.T) {
	s := testServer(t)
	big := `{"density_start":1e14,"density_end":1e19,"padding":"` + strings.Repeat("x", 6<<20) + `"}`
	rec := do(t, s, http.MethodPost, "/api/scan", big)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("oversized body status = %d, want 400", rec.Code)
	}
}
