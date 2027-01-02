// Package server serves the SurveyOS API.
package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

type server struct {
	pool          *pgxpool.Pool
	queries       *database.Queries
	kinde         auth.Kinde
	configKey     string
	clamAVEnabled bool
}

func New(pool *pgxpool.Pool, kinde auth.Kinde, key string, clamAVEnabled bool) *http.Server {
	s := server{pool: pool, queries: database.New(pool), kinde: kinde, configKey: key, clamAVEnabled: clamAVEnabled}
	return &http.Server{
		Addr:              "localhost:8080",
		Handler:           http.NewCrossOriginProtection().Handler(Handler(s)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Minute,
		WriteTimeout:      time.Minute,
	}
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
