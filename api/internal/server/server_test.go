package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	srv := New(nil, auth.Kinde{}, "", true)
	require.Equal(t, "localhost:8080", srv.Addr)
	require.NotNil(t, srv.Handler)
	require.Equal(t, 5*time.Second, srv.ReadHeaderTimeout)
	require.Equal(t, time.Minute, srv.ReadTimeout)
	require.Equal(t, time.Minute, srv.WriteTimeout)
}

func TestUnknownRoute(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/missing", nil)
	response := httptest.NewRecorder()

	New(nil, auth.Kinde{}, "", true).Handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusNotFound, response.Code)
}

func TestHealthRejectsPost(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/health", nil)
	response := httptest.NewRecorder()

	New(nil, auth.Kinde{}, "", true).Handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusMethodNotAllowed, response.Code)
	require.Equal(t, http.MethodGet, response.Header().Get("Allow"))
}

func TestFrontend(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll("public/assets", 0o755))
	require.NoError(t, os.WriteFile("public/index.html", []byte("app"), 0o644))
	require.NoError(t, os.WriteFile("public/assets/main.js", []byte("script"), 0o644))
	require.NoError(t, os.WriteFile("private.txt", []byte("private"), 0o600))
	handler := New(nil, auth.Kinde{}, "", true).Handler
	for _, tc := range []struct {
		method, path string
		status       int
		body, cache  string
	}{
		{"GET", "/", 200, "app", "no-cache"},
		{"GET", "/work/1", 200, "app", "no-cache"},
		{"GET", "/assets/main.js", 200, "script", "public, max-age=31536000, immutable"},
		{"HEAD", "/assets/main.js", 200, "", "public, max-age=31536000, immutable"},
		{"GET", "/assets/missing.js", 404, "", ""},
		{"GET", "/assets/", 404, "", ""},
		{"GET", "/api/v1/missing", 404, "", ""},
		{"GET", "/../private.txt", 404, "", ""},
		{"POST", "/work", 404, "", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Accept", "text/html")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		require.Equal(t, tc.status, w.Code, tc.path)
		require.Equal(t, tc.cache, w.Header().Get("Cache-Control"), tc.path)
		if tc.status == 200 {
			require.Equal(t, tc.body, w.Body.String(), tc.path)
		}
	}
}
