package crypto

import (
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"testing"
)

func TestHash(t *testing.T) {
	s := NewHashService()
	pw := "Secret<123&>"
	h, e := s.CreatePasswordHash(t.Context(), pw)
	require.NoError(t, e)
	cost, e := bcrypt.Cost([]byte(h))
	require.NoError(t, e)
	require.GreaterOrEqual(t, cost, 12)
	old, e := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	require.NoError(t, e)
	for _, hash := range []string{string(old), h} {
		require.True(t, s.ValidatePassword(t.Context(), hash, pw))
	}
}
