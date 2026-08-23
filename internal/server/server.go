package server

import (
	"log"
	"net/http"
)

// Server holds the routing state of the HTTP console.
type Server struct {
	// exampleJSON is the bundled glow-discharge sample returned by
	// GET /api/example. It is injected by main so the same data lives
	// in example/glow-1e16.json on disk and in the binary.
	exampleJSON []byte

	// staticDir is the embedded web/ subtree used for "/".
	staticDir http.FileSystem
}

// New builds a server with the given static assets and example file.
func New(staticDir http.FileSystem, exampleJSON []byte) *Server {
	return &Server{
		exampleJSON: exampleJSON,
		staticDir:   staticDir,
	}
}

// Handler returns the fully wired HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.routes()
}

// ListenAndServe starts the server on addr and blocks until it
// fails. The address is passed through to the net/http layer
// unchanged (":8080" binds all interfaces).
func (s *Server) ListenAndServe(addr string) error {
	mux := s.routes()
	log.Printf("debye-pl web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}
