package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/securecookie"
	"go-onion-boilerplate/config"
)

const csrfLifetime = 3600

// CSRFMiddleware pairs a signed, host-only cookie with a token sent in a header.
// Authentication remains exclusively through the bearer token.
func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()
	for _, origin := range cfg.CSRFTrustedOrigins {
		if err := protection.AddTrustedOrigin(origin); err != nil {
			panic(err)
		}
	}
	name := "csrf"
	if cfg.CSRFSecure {
		name = "__Host-csrf"
	}
	codec := securecookie.New([]byte(cfg.CSRFSecret), nil).MaxAge(csrfLifetime)
	return func(c *gin.Context) {
		r := c.Request
		// Check the scheme as well as the host, including behind TLS termination.
		scheme := "https"
		if !cfg.CSRFSecure && r.TLS == nil {
			scheme = "http"
		}
		origin := r.Header.Get("Origin")
		if protection.Check(r) != nil || (origin != "" && origin != scheme+"://"+r.Host && !slices.Contains(cfg.CSRFTrustedOrigins, origin)) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		var token string
		cookie, err := r.Cookie(name)
		valid := err == nil && codec.Decode(name, cookie.Value, &token) == nil && token != ""
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			if !valid {
				token = rand.Text() + rand.Text()
				signed, err := codec.Encode(name, token)
				if err != nil {
					c.AbortWithStatus(http.StatusInternalServerError)
					return
				}
				http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: signed, Path: "/", MaxAge: csrfLifetime, HttpOnly: true, Secure: cfg.CSRFSecure, SameSite: http.SameSiteLaxMode})
			}
			c.Set("csrf_token", token)
		default:
			if !valid || subtle.ConstantTimeCompare([]byte(token), []byte(r.Header.Get("X-CSRF-Token"))) != 1 {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
		}
	}
}
