// Package server serves the SurveyOS API.
package server

import (
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/go-chi/chi/v5"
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
	router := chi.NewRouter()
	router.NotFound(frontend)
	return &http.Server{
		Addr:              "localhost:8080",
		Handler:           http.NewCrossOriginProtection().Handler(HandlerFromMux(s, router)),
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

// Only browser navigation falls back to React. Missing API routes and assets stay 404s.
func frontend(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || name == "api" || strings.HasPrefix(name, "api/") {
		http.NotFound(w, r)
		return
	}
	asset := strings.HasPrefix(name, "assets/")
	if name == "" || (!asset && path.Ext(name) == "" && strings.Contains(r.Header.Get("Accept"), "text/html")) {
		name = "index.html"
	}
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	file, err := os.OpenInRoot("public", name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if asset {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, name, info.ModTime(), file)
}
