package server

import (
	"net/http"
)

// routes assembles the request multiplexer for the console. The
// static file handler is mounted at "/" so index.html, app.js and
// style.css resolve from the embedded web/ tree.
func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/debye", s.handleDebye)
	mux.HandleFunc("/api/scan", s.handleScan)
	mux.HandleFunc("/api/example", s.handleExample)
	mux.HandleFunc("/api/health", s.handleHealth)

	mux.Handle("/", http.FileServer(s.staticDir))

	var h http.Handler = mux
	h = withLogging(h)
	h = withRecovery(h)
	return h
}

// handleHealth answers a tiny liveness payload, useful for the
// evaluation harness to confirm the process is up.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, errMethodNotAllowed("GET"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// errMethodNotAllowed builds the standard method error message.
func errMethodNotAllowed(want string) error {
	return &APIError{Message: "method not allowed, want " + want}
}
