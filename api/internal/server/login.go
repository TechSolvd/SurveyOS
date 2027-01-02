package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"net/http"
	"slices"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Bootstrap(ctx context.Context, pool *pgxpool.Pool, employee database.BootstrapParams) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	if err = q.LockAccess(ctx); err != nil {
		return err
	}
	id, err := q.Bootstrap(ctx, employee)
	if err != nil {
		return errors.New("unable to initialize first employee")
	}
	if err = q.Audit(ctx, database.AuditParams{
		Actor:    id,
		Action:   "bootstrap",
		RecordID: id,
		Details:  []byte("{}"),
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func cookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		MaxAge:   age,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s server) Login(w http.ResponseWriter, r *http.Request) {
	k, _, err := s.identity(r.Context())
	if err != nil {
		http.Error(w, "Sign-in unavailable", http.StatusServiceUnavailable)
		return
	}
	url, state, err := k.Login(r.Context())
	if err != nil {
		http.Error(w, "Kinde sign-in unavailable", http.StatusServiceUnavailable)
		return
	}
	cookie(w, "__Host-state", state, 600)
	http.Redirect(w, r, url, http.StatusFound)
}

func (s server) Callback(w http.ResponseWriter, r *http.Request) {
	state, err := r.Cookie("__Host-state")
	cookie(w, "__Host-state", "", -1)
	if err != nil || state.Value == "" || state.Value != r.URL.Query().Get("state") {
		http.Error(w, "Invalid sign-in state", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	k, settings, err := s.identity(ctx)
	if err != nil {
		http.Error(w, "Sign-in unavailable", http.StatusServiceUnavailable)
		return
	}
	subject, err := k.Subject(ctx, r.URL.Query().Get("code"), state.Value)
	if err != nil {
		http.Error(w, "Sign-in failed", http.StatusUnauthorized)
		return
	}
	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	if _, err = s.queries.StartSession(ctx, database.StartSessionParams{
		Digest:  digest[:],
		Subject: subject,
	}); err != nil {
		http.Error(w, "Employee access unavailable", http.StatusForbidden)
		return
	}
	cookie(w, "__Host-session", token, settings.Hours*3600)
	http.Redirect(w, r, "/", http.StatusFound)
}

func sessionDigest(r *http.Request) []byte {
	c, err := r.Cookie("__Host-session")
	if err != nil {
		return nil
	}
	digest := sha256.Sum256([]byte(c.Value))
	return digest[:]
}

func (s server) Logout(w http.ResponseWriter, r *http.Request) {
	if err := s.queries.EndSession(r.Context(), sessionDigest(r)); err != nil {
		http.Error(w, "Sign-out failed", http.StatusInternalServerError)
		return
	}
	cookie(w, "__Host-session", "", -1)
	const unavailable = "Signed out of SurveyOS. Kinde sign-out unavailable."
	k, _, err := s.identity(r.Context())
	if err != nil {
		http.Error(w, unavailable, http.StatusServiceUnavailable)
		return
	}
	target, err := k.LogoutURL()
	if err != nil {
		http.Error(w, unavailable, http.StatusServiceUnavailable)
		return
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// Read effective permissions on each request so role changes apply to open sessions.
func (s server) employee(w http.ResponseWriter, r *http.Request, permission string) (database.CurrentEmployeeRow, bool) {
	digest := sessionDigest(r)
	if digest == nil {
		http.Error(w, "Sign in", http.StatusUnauthorized)
		return database.CurrentEmployeeRow{}, false
	}
	e, err := s.queries.CurrentEmployee(r.Context(), digest)
	if err != nil {
		http.Error(w, "Sign in", http.StatusUnauthorized)
		return e, false
	}
	if !e.Privileged && permission != "" && !slices.Contains(e.Permissions, permission) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return e, false
	}
	return e, true
}

func (s server) Session(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "")
	if !ok {
		return
	}
	offices := make([]int, len(e.Offices))
	for i, id := range e.Offices {
		offices[i] = int(id)
	}
	respond(w, EmployeeSession{
		Id:          int(e.ID),
		Name:        e.Name,
		Privileged:  e.Privileged,
		Permissions: e.Permissions,
		Offices:     offices,
	})
}
