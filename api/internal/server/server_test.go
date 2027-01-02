package server

import (
	"net/http"
	"net/http/httptest"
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
