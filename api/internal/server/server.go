// Package server serves the SurveyOS API.
package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

type server struct {
	pool      *pgxpool.Pool
	queries   *database.Queries
	kinde     auth.Kinde
	configKey string
}

func New(pool *pgxpool.Pool, kinde auth.Kinde, key string) *http.Server {
	s := server{pool: pool, queries: database.New(pool), kinde: kinde, configKey: key}
	return &http.Server{Addr: "localhost:8080", Handler: http.NewCrossOriginProtection().Handler(Handler(s))}
}

func respond(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("Failed to write response")
	}
}

func read(w http.ResponseWriter, r *http.Request, value any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(value) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return false
	}
	return true
}
