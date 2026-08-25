package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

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

func decodeRequest(body []byte, kind string, v any) error {
	if err := json.Unmarshal(body, v); err != nil {
		return httpError("malformed %s: %v", kind, err)
	}
	return nil
}

func bodySizeInfo(n int) string {
	return fmt.Sprintf("%d bytes", n)
}

func methodCheck(r *http.Request, want string) error {
	if r.Method != want {
		return errMethodNotAllowed(want)
	}
	return nil
}
