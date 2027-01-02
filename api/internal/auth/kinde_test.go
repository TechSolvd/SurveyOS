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
