package server

import (
	"log/slog"
	"net/http"
)

func (server) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte("OK")); err != nil {
		slog.Error("Failed to write health response")
	}
}
