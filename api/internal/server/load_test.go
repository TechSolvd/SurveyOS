package server

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/stretchr/testify/require"
)

// Exercise the actual HTTP and PostgreSQL paths with separate employee sessions.
func testConcurrentWork(t *testing.T, handler http.Handler, q *database.Queries) {
	t.Helper()
	ctx := t.Context()
	api := httptest.NewServer(handler)
	defer api.Close()
	const users = 25
	tokens := make([]string, users)
	for i := range tokens {
		name := fmt.Sprintf("Test surveyor %d", i)
		employee, err := q.AddEmployee(ctx, database.AddEmployeeParams{
			Name: name, Subject: name, Title: "Survey Technician", RoleID: 3, Active: true,
		})
		require.NoError(t, err)
		require.NoError(t, q.AssignOffice(ctx, database.AssignOfficeParams{EmployeeID: employee, OfficeID: 1}))
		tokens[i] = rand.Text()
		digest := sha256.Sum256([]byte(tokens[i]))
		_, err = q.StartSession(ctx, database.StartSessionParams{Subject: name, Digest: digest[:]})
		require.NoError(t, err)
	}
	for _, method := range []string{"POST", "GET"} {
		start := make(chan struct{})
		durations := make(chan time.Duration, users)
		for _, token := range tokens {
			go func() {
				path := "/api/v1/work"
				var body io.Reader
				expected := http.StatusOK
				if method == http.MethodPost {
					path = "/api/v1/projects"
					expected = http.StatusNoContent
					body = strings.NewReader(`{"key":"load","site":{"office":1,"client":1,"name":"Test parcel","parcel":"Synthetic","service":"Topo"}}`)
				}
				req, err := http.NewRequestWithContext(ctx, method, api.URL+path, body)
				if err != nil {
					t.Error(err)
					durations <- 0
					return
				}
				req.AddCookie(&http.Cookie{Name: "__Host-session", Value: token})
				<-start
				began := time.Now()
				resp, err := api.Client().Do(req)
				if err != nil {
					t.Error(err)
					durations <- 0
					return
				}
				_, err = io.Copy(io.Discard, resp.Body)
				if err != nil {
					t.Error(err)
				}
				if err = resp.Body.Close(); err != nil {
					t.Error(err)
				}
				if resp.StatusCode != expected {
					t.Errorf("%s returned %d", method, resp.StatusCode)
				}
				durations <- time.Since(began)
			}()
		}
		close(start)
		samples := make([]time.Duration, users)
		for i := range samples {
			samples[i] = <-durations
		}
		slices.Sort(samples)
		t.Logf("%d concurrent %s requests, p95 %s", users, method, samples[23])
	}
}
