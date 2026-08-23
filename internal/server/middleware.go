package server

import (
	"log"
	"net/http"
	"time"
)

// statusRecorder captures the response status so the access log can
// report it.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// withLogging wraps a handler with a simple access log line. It is
// applied to the whole mux so every request, static or API, shows up
// with its method, path, status and duration.
func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Microsecond))
	})
}

// withRecovery converts a handler panic into a 500 JSON response so a
// stray bug never crashes the process or leaks a stack trace. The
// primary code path returns errors instead of panicking; this is a
// last-resort safety net.
func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("recovered from panic: %v", rec)
				writeError(w, http.StatusInternalServerError, httpError("internal error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
