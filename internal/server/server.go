package server

import (
	"log"
	"net/http"
)

type Server struct {
	exampleJSON []byte

	staticDir http.FileSystem
}

func New(staticDir http.FileSystem, exampleJSON []byte) *Server {
	return &Server{
		exampleJSON: exampleJSON,
		staticDir:   staticDir,
	}
}

func (s *Server) Handler() http.Handler {
	return s.routes()
}

func (s *Server) ListenAndServe(addr string) error {
	mux := s.routes()
	log.Printf("debye-pl web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}
