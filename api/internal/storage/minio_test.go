package storage

import (
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpen(t *testing.T) {
	secret := rand.Text()
	first, err := Open("s3.example.invalid", "east", "files", "synthetic", secret)
	require.NoError(t, err)
	second, err := Open("objects.example.invalid", "west", "surveys", "synthetic", secret)
	require.NoError(t, err)
	require.Equal(t, "https://s3.example.invalid", first.client.EndpointURL().String())
	require.Equal(t, "https://objects.example.invalid", second.client.EndpointURL().String())
	require.Equal(t, "files", first.name)
	require.Equal(t, "surveys", second.name)
	_, err = Open("objects.example.invalid", "", "surveys", "", "")
	require.Error(t, err)
}
