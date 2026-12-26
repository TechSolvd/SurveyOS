package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type server struct {
	db     *pgxpool.Pool
	origin string
	key    []byte
}
type user struct {
	ID          int
	Name        string
	Admin       bool
	Permissions []string
	Offices     []int
}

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
	tx pgx.Tx
	user
	r *http.Request
}

func (q request) row(sql string, args ...any) pgx.Row { return q.tx.QueryRow(q.Context, sql, args...) }

func (q request) exec(sql string, args ...any) error {
	_, err := q.tx.Exec(q.Context, sql, args...)
	return err
}

func (q request) list(sql string, args ...any) (json.RawMessage, error) {
	var v json.RawMessage
	err := q.row("select coalesce(json_agg(item),'[]') from ("+sql+") item", args...).Scan(&v)
	return v, err
}

func (q request) audit(action string, details any) error {
	return q.exec("insert into audit(actor,action,details) values($1,$2,$3)", q.ID, action, details)
}

type endpoint func(request) (any, error)

func (s server) handle(permission string, fn endpoint) http.HandlerFunc {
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
		defer tx.Rollback(r.Context())
		q := request{Context: r.Context(), tx: tx, r: r}
		cookie, err := r.Cookie("__Host-survey")
		if err != nil {
			http.Error(w, "Sign in", 401)
			return
		}
		// Read current grants and memberships instead of storing access in the cookie.
		err = q.row(`select e.id,e.name,r.privileged,array(select code from grants where role_id=r.id),
 array(select office from memberships where employee=e.id)
 from sessions s join employees e on e.id=s.employee join roles r on r.id=e.role_id
 where digest=$1 and expires>now() and e.active and r.active`, digest(cookie.Value)).Scan(&q.ID, &q.Name, &q.Admin, &q.Permissions, &q.Offices)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Sign in", 401)
			} else {
				report(w, err)
			}
			return
		}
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
		if err = q.exec("delete from retries where actor=$1 and key=$2 and expires<=now()", q.ID, key); err != nil {
			return nil, err
		}
		tag, err := q.tx.Exec(q.Context, `insert into retries values($1,$2,$3,now()+interval '24 hours','null') on conflict do nothing`, q.ID, key, sig)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			var id int
			err = q.row("select result from retries where actor=$1 and key=$2 and signature=$3", q.ID, key, sig).Scan(&id)
			return id, err
		}
		id, err := fn(q, input)
		if err != nil {
			return nil, err
		}
		return id, q.exec("update retries set result=to_jsonb($3::int) where actor=$1 and key=$2", q.ID, key, id)
	}
}

func (s server) routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/login", s.login)
	r.Get("/callback", s.callback)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/me", s.handle("", func(q request) (any, error) { return q.user, nil }))
		r.Post("/logout", s.handle("", func(q request) (any, error) { return nil, q.exec("delete from sessions where employee=$1", q.ID) }))
		s.adminRoutes(r)
		s.intakeRoutes(r)
		s.proposalRoutes(r)
		s.workRoutes(r)
		s.billingRoutes(r)
		s.researchRoutes(r)
		s.documentRoutes(r)
		r.Post("/projects/{id}/stage", s.handle("operations", save(transition)))
	})
	r.Handle("/*", http.FileServer(http.Dir("../web/dist")))
	return r
}

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	s := server{db, os.Getenv("ORIGIN"), []byte(os.Getenv("CONFIG_KEY"))}
	if len(s.key) != 32 || s.origin == "" {
		log.Fatal("Supply ORIGIN and 32-byte CONFIG_KEY")
	}
	if len(os.Args) == 2 && os.Args[1] == "bootstrap" {
		if err = s.bootstrap(ctx); err != nil {
			log.Fatal(fmt.Sprintf("Bootstrap failed (%T)", err))
		}
		return
	}
	srv := http.Server{Addr: "127.0.0.1:8080", Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: time.Minute, WriteTimeout: time.Minute}
	log.Fatal(srv.ListenAndServe())
}
