// Package handler implements the employee application served by SurveyOS.
package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TechSolvd/SurveyOS/api/internal/config"
)

type Server struct {
	db     *pgxpool.Pool
	origin string
	key    []byte
}

// New shares the database pool across all employee handlers.
func New(db *pgxpool.Pool, cfg config.Config) *Server {
	return &Server{db: db, origin: cfg.Origin, key: cfg.Key}
}

func (s Server) Routes(webDir string) http.Handler {
	r := chi.NewRouter()
	r.Get("/login", s.login)
	r.Get("/callback", s.callback)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/me", s.handle("", func(q request) (any, error) { return q.user, nil }))
		r.Post("/logout", s.handle("", func(q request) (any, error) { return nil, q.queries.Logout(q, q.ID) }))
		s.adminRoutes(r)
		s.intakeRoutes(r)
		s.proposalRoutes(r)
		s.workRoutes(r)
		s.scheduleRoutes(r)
		s.timeRoutes(r)
		s.billingRoutes(r)
		s.researchRoutes(r)
		s.documentRoutes(r)
		s.projectRoutes(r)
	})
	r.Handle("/*", http.FileServer(http.Dir(webDir)))
	return r
}
