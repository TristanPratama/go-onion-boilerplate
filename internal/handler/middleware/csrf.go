package middleware

import (
	"go-onion-boilerplate/config"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/csrf"
)

// type csrfContextKey struct{}

// // CSRFMiddleware creates a CSRF protection middleware using gorilla/csrf
// func CSRFMiddleware(cfg config.HTTP) gin.HandlerFunc {
// 	// Build CSRF options with defaults
// 	opts := []csrf.Option{
// 		csrf.Path("/"),
// 		csrf.MaxAge(60), // 1 minute
// 		csrf.HttpOnly(false),
// 		csrf.SameSite(csrf.SameSiteLaxMode),
// 		csrf.Secure(cfg.CSRFSecure),
// 		csrf.RequestHeader("X-CSRF-Token"),
// 		csrf.FieldName("csrf_token"),
// 		csrf.CookieName("_csrf"),
// 		csrf.ErrorHandler(http.HandlerFunc(csrfErrorHandler)),
// 	}
// 	csrfHandler := csrf.Protect([]byte(cfg.CSRFSecret), opts...)

// 	return func(c *gin.Context) {
// 		// Store gin context in request context for error handler access
// 		ctx := context.WithValue(c.Request.Context(), csrfContextKey{}, c)
// 		c.Request = c.Request.WithContext(ctx)

// 		var handler http.HandlerFunc
// 		handler = func(w http.ResponseWriter, r *http.Request) {
// 			token := csrf.Token(r)
// 			c.Set("csrf_token", token)
// 			c.Header("X-CSRF-Token", token)
// 			c.Next()
// 		}

// 		csrfHandler(handler).ServeHTTP(c.Writer, c.Request)
// 	}
// }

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

// csrfErrorHandler handles CSRF validation errors
// func csrfErrorHandler(w http.ResponseWriter, r *http.Request) {
// 	// Retrieve gin context from request context
// 	if c, ok := r.Context().Value(csrfContextKey{}).(*gin.Context); ok {
// 		utils.ResponseForbidden(c, "CSRF token invalid or missing")
// 		return
// 	}

// 	// Fallback if gin context not found
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusForbidden)
// 	w.Write([]byte(`{"status":403,"message":"CSRF token invalid or missing"}`))
// }
