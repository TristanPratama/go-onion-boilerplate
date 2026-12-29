package jwt

import (
	"crypto/rand"
	"github.com/stretchr/testify/require"
	"go-onion-boilerplate/config"
	"testing"
)

func TestIssuerAndExpiry(t *testing.T) {
	cfg := config.JWT{Issuer: "one", SecretKey: rand.Text() + rand.Text(), TokenExpiration: 1}
	s := NewJWTService(cfg)
	token, err := s.GenerateToken(t.Context(), 1, "a@example.com")
	require.NoError(t, err)
	_, err = s.ValidateToken(t.Context(), token)
	require.NoError(t, err)
	cfg.Issuer = "two"
	_, err = NewJWTService(cfg).ValidateToken(t.Context(), token)
	require.Error(t, err)
	cfg.Issuer = "one"
	cfg.TokenExpiration = -1
	token, err = NewJWTService(cfg).GenerateToken(t.Context(), 1, "a@example.com")
	require.NoError(t, err)
	_, err = s.ValidateToken(t.Context(), token)
	require.Error(t, err)
}
