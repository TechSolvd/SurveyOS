package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TechSolvd/SurveyOS/api/internal/auth"

	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	New(nil, auth.Kinde{}, "", true).Handler.ServeHTTP(response, request)

	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "text/plain", response.Header().Get("Content-Type"))
	require.Equal(t, "OK", response.Body.String())
}
