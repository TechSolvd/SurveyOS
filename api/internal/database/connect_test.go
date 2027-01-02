package database

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConnect(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("run with Doppler to test PostgreSQL")
	}

	pool, err := Connect(url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	ctx := t.Context()
	require.NoError(t, pool.Ping(ctx))

	var result, major int
	err = pool.QueryRow(ctx, "SELECT 1, current_setting('server_version_num')::int / 10000").Scan(&result, &major)
	require.NoError(t, err)
	require.Equal(t, 1, result)
	require.Equal(t, 19, major)
}

func TestConnectInvalidURL(t *testing.T) {
	pool, err := Connect("postgres://localhost:invalid/surveyos")
	require.EqualError(t, err, "database initialization failed")
	require.Nil(t, pool)
}
