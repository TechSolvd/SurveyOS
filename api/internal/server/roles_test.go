package server

import (
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"
	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/stretchr/testify/require"
)

func TestAccess(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires an empty, migrated test database")
	}
	db, err := database.Connect(url)
	require.NoError(t, err)
	defer db.Close()
	require.True(t, strings.HasPrefix(db.Config().ConnConfig.Database, "surveyos_test_"))
	ctx := t.Context()
	first := database.BootstrapParams{Subject: "synthetic", Name: "Test administrator", Initials: "TA", Email: "test@example.invalid"}
	require.NoError(t, Bootstrap(ctx, db, first))
	require.Error(t, Bootstrap(ctx, db, first))
	kinde := auth.Kinde{Issuer: "https://id.example.invalid", ClientID: "test", Secret: "synthetic", Callback: "https://app.example.invalid/api/v1/callback"}
	handler := New(db, kinde, "", true).Handler
	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	q := database.New(db)
	_, err = q.StartSession(ctx, database.StartSessionParams{Digest: digest[:], Subject: first.Subject})
	require.NoError(t, err)
	call := func(method, path, body string) int {
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "__Host-session", Value: token})
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	require.Equal(t, 200, call("GET", "roles", ""))
	require.Equal(t, 204, call("POST", "roles/save", `{"name":"Accounting","active":true,"permissions":["accounting","invoicing"]}`))
	require.Equal(t, 409, call("POST", "roles/save", `{"id":1,"version":1,"name":"Disabled"}`))
	require.Equal(t, 400, call("POST", "roles/save", `{"name":"Escalation","permissions":["application"]}`))
	roles, err := q.ListRoles(ctx)
	require.NoError(t, err)
	require.Len(t, roles, 4)
	testProjects(t, call, db)
	testUploads(t, handler, token)
	testProviderSwitch(t, q)
	require.Equal(t, 204, call("POST", "services/save", `{"name":"Boundary"}`))
	require.Equal(t, 200, call("GET", "services", ""))
	require.Equal(t, 200, call("POST", "documents", `{"id":1}`))
	require.Equal(t, 204, call("POST", "staff/save", `{"name":"Accounts","title":"Office Admin","active":true,"role":4,"subject":"accounts","offices":[1]}`))
	adminSession := token
	token = rand.Text()
	digest = sha256.Sum256([]byte(token))
	_, err = q.StartSession(ctx, database.StartSessionParams{Digest: digest[:], Subject: "accounts"})
	require.NoError(t, err)
	accounts := token
	require.Equal(t, 200, call("GET", "billing/projects", ""))
	require.Equal(t, 403, call("GET", "configuration", ""))
	require.Equal(t, 403, call("POST", "payments", `{}`))
	token = adminSession
	require.Equal(t, 204, call("POST", "roles/save", `{"id":4,"version":1,"name":"Accounts","active":true,"permissions":[]}`))
	token = accounts
	require.Equal(t, 403, call("GET", "billing/projects", ""))
	token = adminSession
	require.Equal(t, 409, call("POST", "staff/save", `{"id":1,"version":1,"active":false,"name":"Admin","subject":"synthetic","role":1,"title":"IT"}`))
	require.Equal(t, 204, call("POST", "staff/save", `{"name":"Staff","title":"PLS","active":true,"role":3,"subject":"staff","offices":[1]}`))
	admin := token
	token = rand.Text()
	digest = sha256.Sum256([]byte(token))
	_, err = q.StartSession(ctx, database.StartSessionParams{Digest: digest[:], Subject: "staff"})
	require.NoError(t, err)
	staff := token
	require.Equal(t, 403, call("GET", "staff", ""))
	require.Equal(t, 403, call("GET", "billing/projects", ""))
	require.Equal(t, 403, call("POST", "billing", `{"id":1}`))
	require.Equal(t, 403, call("GET", "performance", ""))
	require.Equal(t, 403, call("POST", "hr", `{"employee":1}`))
	require.Equal(t, 403, call("GET", "roles", ""))
	token = admin
	require.Equal(t, 204, call("POST", "staff/save", `{"id":3,"version":1,"name":"Staff","title":"PLS","active":true,"role":2,"subject":"staff","offices":[1]}`))
	token = staff
	require.Equal(t, 200, call("GET", "staff", ""))
	require.Equal(t, 403, call("GET", "roles", ""))
	require.Equal(t, 403, call("POST", "staff/save", `{"id":3,"version":2,"name":"Staff","title":"PLS","active":true,"role":1,"subject":"staff"}`))
	token = admin
	require.Equal(t, 204, call("POST", "staff/save", `{"id":3,"version":2,"name":"Staff","title":"PLS","active":false,"role":2,"subject":"staff"}`))
	token = staff
	require.Equal(t, 401, call("GET", "session", ""))
	token = admin
	require.Equal(t, 204, call("POST", "offices", `{"name":"West","zone":"America/Los_Angeles"}`))
	require.Equal(t, 204, call("POST", "clients", `{"name":"West company","office":2,"key":"west"}`))
	require.Equal(t, 204, call("POST", "projects", `{"key":"west","site":{"name":"West","service":"Topo","office":2,"client":2,"parcel":"West"}}`))
	require.Equal(t, 409, call("POST", "visits", `{"work":4,"activity":"Field","crew":[1],"starts":"2026-12-30T07:00","ends":"2026-12-30T08:00","key":"other office"}`))
	require.Equal(t, 204, call("POST", "stage", `{"id":1,"version":2,"stage":"Hold"}`))
	require.Equal(t, 403, call("POST", "time", `{"work":1,"day":"2026-12-30","activity":"Travel","minutes":15,"key":"held"}`))
	require.Equal(t, 204, call("POST", "time", `{"work":1,"day":"2026-12-30","activity":"Travel","minutes":15,"id":1,"version":2}`))
	require.Equal(t, 403, call("POST", "tasks", `{"work":1,"employee":1,"description":"Extra","due":"2026-12-31","key":"extra"}`))
	require.Equal(t, 204, call("POST", "tasks/close", `{"work":1,"id":1,"status":"Cancelled"}`))
	require.Equal(t, 204, call("POST", "visits/status", `{"work":1,"id":1,"status":"Cancelled"}`))
	require.Equal(t, 204, call("POST", "stage", `{"id":1,"version":3,"stage":"Research"}`))
	testConcurrentWork(t, handler, q)
	r := httptest.NewRequest("POST", "/api/v1/logout?redirect=https://other.invalid", nil)
	r.AddCookie(&http.Cookie{Name: "__Host-session", Value: token})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	require.Equal(t, http.StatusSeeOther, w.Code)
	require.Equal(t, "https://id.example.invalid/logout?redirect=https%3A%2F%2Fapp.example.invalid%2F", w.Header().Get("Location"))
	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, "__Host-session", cookies[0].Name)
	require.Negative(t, cookies[0].MaxAge)
	require.Equal(t, 401, call("GET", "roles", ""))

	digest = sha256.Sum256([]byte(token))
	_, err = q.StartSession(ctx, database.StartSessionParams{Digest: digest[:], Subject: first.Subject})
	require.NoError(t, err)
	handler = New(db, auth.Kinde{}, "", true).Handler
	require.Equal(t, 503, call("POST", "logout", ""))
	require.Equal(t, 401, call("GET", "roles", ""))
}
