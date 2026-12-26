package handler

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type user EmployeeAccess

func (u user) can(code string) bool {
	return u.Admin || code == "" || slices.Contains(u.Permissions, code)
}

type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }

var (
	forbidden = problem{403, "Access denied"}
	conflict  = problem{409, "This record changed. Refresh before saving."}
)

func invalid(message string) error { return problem{422, message} }

func report(w http.ResponseWriter, err error) {
	var p problem
	var dbErr *pgconn.PgError
	switch {
	case errors.As(err, &p):
	case errors.Is(err, pgx.ErrNoRows):
		p = conflict
	case errors.As(err, &dbErr) && dbErr.Code == "23P01":
		p = problem{409, "Crew already reserved during this time."}
	case errors.As(err, &dbErr) && dbErr.Code == "23505":
		p = problem{409, "This record already exists."}
	case errors.As(err, &dbErr) && (dbErr.Code[:2] == "22" || dbErr.Code[:2] == "23"):
		p = problem{422, "Check the values and related records."}
	default:
		log.Printf("request failed (%T)", err)
		p = problem{500, "Could not complete request."}
	}
	http.Error(w, p.message, p.status)
}

type request struct {
	context.Context
	queries *repository.Queries
	user
	r *http.Request
}

func (q request) audit(action string, details any) error {
	return q.queries.Audit(q, repository.AuditParams{
		Actor:   q.ID,
		Action:  action,
		Details: details,
	})
}

type endpoint func(request) (any, error)

func (s Server) handle(permission string, fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == "POST" && r.Header.Get("Origin") != s.origin {
			report(w, forbidden)
			return
		}
		tx, err := s.db.Begin(r.Context())
		if err != nil {
			report(w, err)
			return
		}
		defer func() { _ = tx.Rollback(r.Context()) }()
		q := request{Context: r.Context(), queries: repository.New(tx), r: r}
		cookie, err := r.Cookie("__Host-survey")
		if err != nil {
			http.Error(w, "Sign in", http.StatusUnauthorized)
			return
		}
		// Read current grants and memberships instead of storing access in the cookie.
		current, err := q.queries.EffectiveAccess(q, digest(cookie.Value))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Sign in", http.StatusUnauthorized)
			} else {
				report(w, err)
			}
			return
		}
		q.user = user{ID: current.ID, Name: current.Name, Admin: current.Privileged, Permissions: current.Permissions, Offices: current.Offices}
		if !q.can(permission) {
			report(w, forbidden)
			return
		}
		result, err := fn(q)
		if err == nil {
			err = tx.Commit(r.Context())
		}
		if err != nil {
			report(w, err)
			return
		}
		if file, ok := result.(attachment); ok {
			file.write(w)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	}
}

func digest(value string) []byte { h := sha256.Sum256([]byte(value)); return h[:] }

// Save the receipt in the same transaction as the change. A retry returns
// only the original identifier, never a snapshot of sensitive record data.
func save[T any](fn func(request, T) (int, error)) endpoint {
	return func(q request) (any, error) {
		var input T
		body, err := io.ReadAll(io.LimitReader(q.r.Body, 1<<20))
		key := q.r.Header.Get("Idempotency-Key")
		if err != nil || len(body) >= 1<<20 || json.Unmarshal(body, &input) != nil || key == "" {
			return nil, invalid("Invalid form or missing retry key.")
		}
		sig := digest(q.r.URL.RequestURI() + "\n" + string(body))
		if err = q.queries.ExpireRetry(q, repository.ExpireRetryParams{
			Actor: q.ID,
			Key:   key,
		}); err != nil {
			return nil, err
		}
		tag, err := q.queries.ClaimRetry(q, repository.ClaimRetryParams{
			Actor: q.ID,
			Key:   key,
			Sig:   sig,
		})
		if err != nil {
			return nil, err
		}
		if tag == 0 {
			var id int
			id, err = q.queries.GetReceipt(q, repository.GetReceiptParams{
				Actor: q.ID,
				Key:   key,
				Sig:   sig,
			})
			return id, err
		}
		id, err := fn(q, input)
		if err != nil {
			return nil, err
		}
		return id, q.queries.SaveReceipt(q, repository.SaveReceiptParams{
			Actor: q.ID,
			Key:   key,
			ID:    id,
		})
	}
}
