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

// CORSMiddleware creates a production-ready CORS middleware
func CORSMiddleware(cfg config.HTTP) gin.HandlerFunc {
	// Pre-compute values for performance
	allowOrigins := buildLookupMap(cfg.CORSAllowOrigins, nil)
	allowAllOrigins := len(cfg.CORSAllowOrigins) == 1 && cfg.CORSAllowOrigins[0] == "*"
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

		if !handleCORSOrigin(c, origin, allowAllOrigins, allowOrigins, cfg.CORSAllowCredentials) {
			return
		}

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

func handleCORSOrigin(c *gin.Context, origin string, allowAllOrigins bool, allowOrigins map[string]bool, allowCredentials bool) bool {
	if allowAllOrigins {
		setAllowOriginHeader(c, origin, allowCredentials)
		return true
	}

	if isOriginAllowed(origin, allowOrigins) {
		c.Header(headerAllowOrigin, origin)
		return true
	}

	return rejectCORSOrigin(c)
}

func setAllowOriginHeader(c *gin.Context, origin string, allowCredentials bool) {
	if allowCredentials {
		c.Header(headerAllowOrigin, origin)
		return
	}

	c.Header(headerAllowOrigin, "*")
}

func rejectCORSOrigin(c *gin.Context) bool {
	if c.Request.Method == http.MethodOptions {
		c.AbortWithStatus(http.StatusForbidden)
		return false
	}

	utils.ResponseForbidden(c, "Origin not allowed")
	return false
}

func setCORSCommonHeaders(c *gin.Context, allowCredentials bool) {
	// Vary header is important for caching
	c.Header(headerVary, "Origin")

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
		key := v
		if normalize != nil {
			key = normalize(v)
		}
		m[key] = true
	}
	return m
}

// isOriginAllowed checks if origin is in allowed list
// Supports exact match and wildcard subdomains
func isOriginAllowed(origin string, allowedOrigins map[string]bool) bool {
	// Exact match
	if allowedOrigins[origin] {
		return true
	}

	// Check for wildcard subdomain patterns (e.g., "*.example.com")
	for allowed := range allowedOrigins {
		if strings.HasPrefix(allowed, "*.") {
			domain := allowed[2:]
			if strings.HasSuffix(origin, domain) {
				prefix := strings.TrimSuffix(origin, domain)
				if strings.HasSuffix(prefix, ".") || strings.HasSuffix(prefix, "://") {
					return true
				}
			}
		}
	}

	return false
}
