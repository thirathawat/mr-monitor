package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// handlerFunc answers a request, or returns why it is refused before it wrote
// anything.
type handlerFunc func(w http.ResponseWriter, r *http.Request) error

// ServeHTTP answers the request with the refusal when there is one.
func (f handlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := f(w, r); err != nil {
		writeRefusal(w, r, err)
	}
}

// refusals tells the status and the code of each error a client can act on.
var refusals = []struct {
	err    error
	status int
	code   string
}{
	{errCrossSite, http.StatusForbidden, "CROSS_SITE"},
	{errForeignHost, http.StatusForbidden, "FOREIGN_HOST"},
	{errNotFound, http.StatusNotFound, "NOT_FOUND"},
}

type refusalJSON struct {
	Error refusalErrorJSON `json:"error"`
}

type refusalErrorJSON struct {
	Code string `json:"code"`
}

// writeRefusal answers with the code of err.
func writeRefusal(w http.ResponseWriter, r *http.Request, err error) {
	status, code := explain(err)
	if err := writeJSON(w, status, refusalJSON{Error: refusalErrorJSON{Code: code}}); err != nil {
		slog.ErrorContext(r.Context(), "write refusal", "error", err)
	}
}

func explain(err error) (status int, code string) {
	for _, refusal := range refusals {
		if errors.Is(err, refusal.err) {
			return refusal.status, refusal.code
		}
	}
	return http.StatusInternalServerError, "UNEXPECTED"
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode the response: %w", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Debug("write response", "error", err)
	}
	return nil
}
