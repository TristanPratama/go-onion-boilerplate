package middleware

import (
	"go-onion-boilerplate/config"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"
)

func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc {

	return func(c *gin.Context) {

		gorillaCSRF := csrf.Protect(
			[]byte(cfg.CSRFSecret),
			csrf.Path("/"),
			csrf.MaxAge(60), // 1 minute
			csrf.HttpOnly(false),
			csrf.SameSite(csrf.SameSiteLaxMode),
			csrf.Secure(cfg.CSRFSecure),
			csrf.RequestHeader("X-CSRF-Token"),
			csrf.TrustedOrigins([]string{"127.0.0.1:8081"}),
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

		handler.ServeHTTP(c.Writer, c.Request)
	}
}
