package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type fixture struct {
	*testing.T
	db                       *pgxpool.Pool
	app                      http.Handler
	admin, manager, staff    string
	office, staffID, adminID int
}

func setup(t *testing.T) *fixture {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required")
	}
	db, err := pgxpool.New(t.Context(), url)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	f := &fixture{T: t, db: db, app: Server{db, "https://test", randBytes(32)}.Routes("../../../web/dist"), admin: token(), manager: token(), staff: token()}
	require.NoError(t, db.QueryRow(t.Context(), "insert into offices(name,address,zone) values($1,'','America/New_York') returning id", token()).Scan(&f.office))
	for i, key := range []string{f.admin, f.manager, f.staff} {
		var id int
		require.NoError(t, db.QueryRow(t.Context(), `insert into employees(name,initials,title,email,subject,role_id)
 values('Test','TS','PLS','',$1,$2) returning id`, token(), i+1).Scan(&id))
		_, err = db.Exec(t.Context(), "insert into sessions values($1,$2,now()+interval '1 hour')", digest(key), id)
		require.NoError(t, err)
		_, err = db.Exec(t.Context(), "insert into memberships values($1,$2)", id, f.office)
		require.NoError(t, err)
		if i == 0 {
			f.adminID = id
		}
		if i == 2 {
			f.staffID = id
		}
	}
	return f
}

func uuid() string { return fmt.Sprintf("%x", randBytes(16)) }
func (f *fixture) call(session, path string, data any, status int) string {
	f.Helper()
	return f.send(session, path, data, status, uuid())
}

func (f *fixture) send(session, path string, data any, status int, key string) string {
	f.Helper()
	b, err := json.Marshal(data)
	require.NoError(f.T, err)
	method := "POST"
	if data == nil {
		method = "GET"
	}
	r := httptest.NewRequest(method, "/api/v1/"+path, bytes.NewReader(b))
	r.AddCookie(&http.Cookie{Name: "__Host-survey", Value: session})
	r.Header.Set("Origin", "https://test")
	r.Header.Set("Idempotency-Key", key)
	w := httptest.NewRecorder()
	f.app.ServeHTTP(w, r)
	require.Equal(f.T, status, w.Code, "%s %s", path, w.Body.String())
	return w.Body.String()
}

func TestAccess(t *testing.T) {
	f := setup(t)
	f.call(f.staff, "employees", nil, 403)
	f.call(f.manager, "employees", nil, 200)
	f.call(f.manager, "permissions", nil, 403)
	f.call(f.admin, "permissions", nil, 200)
	e := employeeForm{ID: f.staffID, Revision: 1, Active: true, Role: 1, Title: "Researcher", Name: "Test", Offices: []int{f.office}}
	require.NoError(t, f.db.QueryRow(t.Context(), "select subject from employees where id=$1", e.ID).Scan(&e.Subject))
	f.call(f.manager, "employees", e, 403)
	r := roleForm{Name: token(), Active: true, Permissions: []string{"accounting"}}
	f.call(f.manager, "roles", r, 403)
	require.NoError(t, json.Unmarshal([]byte(f.call(f.admin, "roles", r, 200)), &r.ID))
	e.Role = r.ID
	f.call(f.admin, "employees", e, 200)
	require.Contains(t, f.call(f.staff, "me", nil, 200), "accounting")
	r.Permissions = nil
	r.Revision = 1
	f.call(f.admin, "roles", r, 200)
	require.NotContains(t, f.call(f.staff, "me", nil, 200), "accounting")
	e.Active = false
	e.Revision++
	f.call(f.manager, "employees", e, 200)
	f.call(f.staff, "me", nil, 401)
}

// Restrict this transaction's view to the fixture admin. Roll back even on failure.
func TestLastAdministrator(t *testing.T) {
	f := setup(t)
	tx, err := f.db.Begin(t.Context())
	require.NoError(t, err)
	defer func() { _ = tx.Rollback(t.Context()) }()
	q := request{Context: t.Context(), queries: repository.New(tx), user: user{ID: f.adminID, Admin: true}}
	_, err = tx.Exec(t.Context(), "update employees set active=false where id<>$1", f.adminID)
	require.NoError(t, err)
	_, err = employee(q, employeeForm{ID: f.adminID, Revision: 1, Role: 3, Subject: token(), Title: "IT", Name: "Test", Active: true})
	require.ErrorContains(t, err, "one active SuperUser")
}
