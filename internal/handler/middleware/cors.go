package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"go-onion-boilerplate/config"
	"go-onion-boilerplate/pkg/utils"

	"github.com/gin-gonic/gin"
)

const (
	headerAllowOrigin      = "Access-Control-Allow-Origin"
	headerVary             = "Vary"
	headerAllowCredentials = "Access-Control-Allow-Credentials"
	headerAllowMethods     = "Access-Control-Allow-Methods"
	headerAllowHeaders     = "Access-Control-Allow-Headers"
	headerMaxAge           = "Access-Control-Max-Age"
	headerExposeHeaders    = "Access-Control-Expose-Headers"
)

// CORSMiddleware accepts only configured origins and methods.
func CORSMiddleware(cfg config.HTTP) gin.HandlerFunc {
	// Pre-compute values for performance
	allowOrigins := buildLookupMap(cfg.CORSAllowOrigins, nil)

	allowMethods := strings.Join(cfg.CORSAllowMethods, ", ")
	allowMethodsMap := buildLookupMap(cfg.CORSAllowMethods, strings.ToUpper)
	allowHeaders := strings.Join(cfg.CORSAllowHeaders, ", ")
	exposeHeaders := strings.Join(cfg.CORSExposeHeaders, ", ")
	maxAge := strconv.Itoa(cfg.CORSMaxAge)

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		if origin == "" {
			c.Next()
			return
		}

		if !allowOrigins[origin] {
			rejectCORSOrigin(c)
			return
		}
		c.Header(headerAllowOrigin, origin)
		setCORSCommonHeaders(c, cfg.CORSAllowCredentials)

		if c.Request.Method == http.MethodOptions {
			handleCORSPreflight(c, allowMethodsMap, allowMethods, allowHeaders, cfg.CORSMaxAge, maxAge)
			return
		}

		if !validateCORSActualMethod(c, allowMethodsMap) {
			return
		}

		setCORSExposeHeaders(c, exposeHeaders)
		c.Next()
	}
}

func rejectCORSOrigin(c *gin.Context) {
	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}

	utils.ResponseForbidden(c, "Origin not allowed")

}

func setCORSCommonHeaders(c *gin.Context, allowCredentials bool) {
	// Vary header is important for caching
	c.Writer.Header().Add(headerVary, "Origin")

	if allowCredentials {
		c.Header(headerAllowCredentials, "true")
	}
}

func handleCORSPreflight(c *gin.Context, allowMethodsMap map[string]bool, allowMethods, allowHeaders string, maxAgeSeconds int, maxAge string) {
	requestedMethod := c.Request.Header.Get("Access-Control-Request-Method")
	if requestedMethod != "" && !allowMethodsMap[requestedMethod] {
		utils.ResponseForbidden(c, "Method "+requestedMethod+" not allowed")
		return
	}

	setCORSPreflightHeaders(c, allowMethods, allowHeaders, maxAgeSeconds, maxAge)
	c.AbortWithStatus(http.StatusNoContent)
}

func setCORSPreflightHeaders(c *gin.Context, allowMethods, allowHeaders string, maxAgeSeconds int, maxAge string) {
	if allowMethods != "" {
		c.Header(headerAllowMethods, allowMethods)
	}

	if allowHeaders != "" {
		c.Header(headerAllowHeaders, allowHeaders)
	}

	if maxAgeSeconds > 0 {
		c.Header(headerMaxAge, maxAge)
	}
}

func validateCORSActualMethod(c *gin.Context, allowMethodsMap map[string]bool) bool {
	if allowMethodsMap[c.Request.Method] {
		return true
	}

	utils.ResponseMethodNotAllowed(c, "Method "+c.Request.Method+" not allowed")
	return false
}

func setCORSExposeHeaders(c *gin.Context, exposeHeaders string) {
	if exposeHeaders != "" {
		c.Header(headerExposeHeaders, exposeHeaders)
	}
}

// buildLookupMap creates a map for O(1) lookup; optionally normalizes keys.
func buildLookupMap(values []string, normalize func(string) string) map[string]bool {
	m := make(map[string]bool, len(values))
	for _, v := range values {
		key := strings.TrimSpace(v)
		if normalize != nil {
			key = normalize(key)
		}
		m[key] = true
	}
	return m
}
