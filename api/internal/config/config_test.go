package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadDatabaseURL(t *testing.T) {
	const url = "postgres://localhost/surveyos"
	t.Setenv("DATABASE_URL", url)

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, url, cfg.DatabaseURL)
}

func TestLoadMissingDatabaseURL(t *testing.T) {
	// Setenv restores the original environment after the test.
	t.Setenv("DATABASE_URL", "")
	require.NoError(t, os.Unsetenv("DATABASE_URL"))

	_, err := Load()
	require.EqualError(t, err, "DATABASE_URL is required")
}

func TestLoadEmptyDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	require.EqualError(t, err, "DATABASE_URL is required")
}

func TestClamAVEnabled(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/surveyos")
	for _, value := range []string{"", "true", "false"} {
		t.Setenv("CLAMAV_ENABLED", value)
		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, value != "false", cfg.ClamAVEnabled)
	}
	t.Setenv("CLAMAV_ENABLED", "flase")
	_, err := Load()
	require.EqualError(t, err, "CLAMAV_ENABLED must be true or false")
}

func TestHTTPAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/surveyos")
	for _, addr := range []string{"", ":8080"} {
		t.Setenv("HTTP_ADDR", addr)
		cfg, err := Load()
		require.NoError(t, err)
		require.Equal(t, addr, cfg.HTTPAddr)
	}
	t.Setenv("HTTP_ADDR", ":5432")
	_, err := Load()
	require.Error(t, err)
}
