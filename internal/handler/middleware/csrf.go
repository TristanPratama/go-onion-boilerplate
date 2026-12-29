package middleware

import (
	"go-onion-boilerplate/config"
	"net/http"
	"net/url"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"
)

func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc {

	return func(c *gin.Context) {

		r := c.Request
		hosts := []string{}
		for _, origin := range cfg.CSRFTrustedOrigins {
			u, err := url.Parse(origin)
			if err == nil {
				hosts = append(hosts, u.Host)
			}
		}
		if !cfg.CSRFSecure && r.TLS == nil {
			r = csrf.PlaintextHTTPRequest(r)
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			scheme := "https"
			if !cfg.CSRFSecure && r.TLS == nil {
				scheme = "http"
			}
			if origin != scheme+"://"+r.Host && !slices.Contains(cfg.CSRFTrustedOrigins, origin) {
				c.AbortWithStatus(403)
				return
			}
		}
		gorillaCSRF := csrf.Protect(
			[]byte(cfg.CSRFSecret),
			csrf.Path("/"),
			csrf.MaxAge(3600), // 1 hour
			csrf.HttpOnly(true),
			csrf.SameSite(csrf.SameSiteLaxMode),
			csrf.Secure(cfg.CSRFSecure),
			csrf.RequestHeader("X-CSRF-Token"),
			csrf.TrustedOrigins(hosts),
			csrf.ErrorHandler(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": csrf.FailureReason(r).Error(),
				})
			})),
		)

		handler := gorillaCSRF(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c.Request = r
			c.Next()
		}))

		handler.ServeHTTP(c.Writer, r)
	}
}
