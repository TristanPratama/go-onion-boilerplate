package middleware

import (
	"crypto/rand"
	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/require"
	"go-onion-boilerplate/config"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	for _, method := range []string{"GET", "OPTIONS"} {
		for _, origin := range []string{"https://app.test", "https://evil.test"} {
			r := gin.New()
			r.Use(CORSMiddleware(config.HTTP{CORSAllowOrigins: []string{"https://app.test"}, CORSAllowMethods: []string{"GET"}, CORSAllowCredentials: true}))
			r.GET("/", func(c *gin.Context) { c.Status(204) })
			req := httptest.NewRequest(method, "/", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", "GET")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if origin == "https://app.test" {
				require.Equal(t, 204, w.Code)
				require.Equal(t, "true", w.Header().Get(headerAllowCredentials))
				require.Equal(t, origin, w.Header().Get(headerAllowOrigin))
			} else {
				require.Equal(t, 403, w.Code)
				require.Empty(t, w.Header().Get(headerAllowCredentials))
				require.Empty(t, w.Header().Get(headerAllowOrigin))
			}
		}
	}
}
func TestCSRF(t *testing.T) {
	r := gin.New()
	r.Use(CSRFMiddleware(config.HTTP{CSRFSecret: rand.Text() + rand.Text(), CSRFSecure: true, CSRFTrustedOrigins: []string{"https://app.test"}}))
	r.GET("/", func(c *gin.Context) { c.String(200, "%s", c.GetString("csrf_token")) })
	r.POST("/", func(c *gin.Context) { c.Status(204) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "https://api.test/", nil))
	cookie := w.Result().Cookies()[0]
	require.Equal(t, 3600, cookie.MaxAge)
	require.True(t, cookie.HttpOnly && cookie.Secure)
	for _, tc := range []struct{ token, cookie string }{{"", cookie.Value}, {"bad", cookie.Value}, {w.Body.String(), "tampered"}} {
		req := httptest.NewRequest("POST", "https://api.test/", nil)
		req.Header.Set("X-CSRF-Token", tc.token)
		bad := *cookie
		bad.Value = tc.cookie
		req.AddCookie(&bad)
		out := httptest.NewRecorder()
		r.ServeHTTP(out, req)
		require.Equal(t, 403, out.Code)
	}
	for origin, status := range map[string]int{"https://app.test": 204, "https://evil.test": 403, "http://app.test": 403} {
		req := httptest.NewRequest("POST", "https://api.test/", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("X-CSRF-Token", w.Body.String())
		req.AddCookie(cookie)
		out := httptest.NewRecorder()
		r.ServeHTTP(out, req)
		require.Equal(t, status, out.Code, out.Body.String())
	}
}
func TestBodyLimit(t *testing.T) {
	r := gin.New()
	r.Use(BodyLimit(4))
	r.POST("/", func(c *gin.Context) { c.Status(204) })
	for _, kind := range []string{"application/json", "application/x-www-form-urlencoded"} {
		for body, status := range map[string]int{"1234": 204, "12345": 413} {
			req := httptest.NewRequest("POST", "/", strings.NewReader(body))
			req.Header.Set("Content-Type", kind)
			req.ContentLength = -1
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			require.Equal(t, status, w.Code)
		}
	}
}

func TestSelfOnly(t *testing.T) {
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Set("user_id", uint64(1)) }, SelfOnly())
	r.GET("/:id", func(c *gin.Context) { c.Status(204) })
	for path, status := range map[string]int{"/1": 204, "/2": 404} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		require.Equal(t, status, w.Code)
	}
}
