package config

import (
	"crypto/rand"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	c := Config{JWT: JWT{Issuer: "api", SecretKey: rand.Text() + rand.Text(), TokenExpiration: 1}, HTTP: HTTP{CSRFSecret: rand.Text() + rand.Text(), BodyLimit: 1}, Postgres: Postgres{SSLMode: "verify-full"}}
	require.NoError(t, c.validate())
	for _, f := range []func(*Config){
		func(c *Config) { c.CSRFSecret = "" }, func(c *Config) { c.SecretKey = "short" }, func(c *Config) { c.SecretKey = strings.Repeat("x", 40) }, func(c *Config) { c.CSRFSecret = c.SecretKey }, func(c *Config) { c.CORSAllowOrigins = []string{"*"} }, func(c *Config) { c.SSLMode = "disable" },
	} {
		bad := c
		f(&bad)
		require.Error(t, bad.validate())
	}
}
