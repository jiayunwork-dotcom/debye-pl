package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// readBody reads at most max bytes from the request body. It rejects
// oversized and empty payloads with descriptive errors so the JSON
// layer never has to guess.
func readBody(r *http.Request, max int64) ([]byte, error) {
	if r.Body == nil {
		return nil, httpError("empty request body")
	}
	defer r.Body.Close()
	if r.ContentLength > max {
		return nil, httpError("request body too large")
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err != nil {
		return nil, httpError("read body: %v", err)
	}
	if int64(len(data)) > max {
		return nil, httpError("request body too large")
	}
	if len(data) == 0 {
		return nil, httpError("empty request body")
	}
	return data, nil
}

// decodeRequest parses the request payload into v and converts any
// JSON failure into an *APIError labelled with the endpoint kind.
func decodeRequest(body []byte, kind string, v any) error {
	if err := json.Unmarshal(body, v); err != nil {
		return httpError("malformed %s: %v", kind, err)
	}
	return nil
}

// bodySizeInfo formats a byte count for diagnostics.
func bodySizeInfo(n int) string {
	return fmt.Sprintf("%d bytes", n)
}

// methodCheck answers nil when the request method matches want and an
// *APIError otherwise. Keeping the check here avoids repeating the
// method guard in every handler.
func methodCheck(r *http.Request, want string) error {
	if r.Method != want {
		return errMethodNotAllowed(want)
	}
	return nil
}
