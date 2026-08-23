package server

import (
	"net/http"
)

// handleExample serves GET /api/example returning the bundled
// glow-discharge sample. The page loads this on startup so one click
// gets a working, physically plausible input.
func (s *Server) handleExample(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed("GET"))
		return
	}
	if len(s.exampleJSON) == 0 {
		writeError(w, http.StatusInternalServerError, &APIError{Message: "example data not embedded"})
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(s.exampleJSON)
}

// ExampleJSON exposes the bundled sample for tests and the CLI.
func (s *Server) ExampleJSON() []byte {
	return s.exampleJSON
}
