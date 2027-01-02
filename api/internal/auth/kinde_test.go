package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoginRejectsInvalidConfiguration(t *testing.T) {
	for _, issuer := range []string{"", "http://example.invalid"} {
		k := Kinde{Issuer: issuer, ClientID: "test", Secret: "synthetic", Callback: "https://example.invalid/api/v1/callback"}
		_, _, err := k.Login(t.Context())
		require.Error(t, err)
	}
}

func TestLogoutURL(t *testing.T) {
	k := Kinde{Issuer: "https://id.example.invalid/", ClientID: "test", Secret: "synthetic", Callback: "http://localhost:5173/api/v1/callback?key=value"}
	target, err := k.LogoutURL()
	require.NoError(t, err)
	require.Equal(t, "https://id.example.invalid/logout?redirect=http%3A%2F%2Flocalhost%3A5173%2F", target)

	k.Callback = "http://example.invalid/api/v1/callback"
	_, err = k.LogoutURL()
	require.Error(t, err)
}
