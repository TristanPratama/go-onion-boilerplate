package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"go-onion-boilerplate/config"
	"go-onion-boilerplate/pkg/utils"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware creates a production-ready CORS middleware
func CORSMiddleware(cfg config.HTTP) gin.HandlerFunc {
	// Pre-compute values for performance
	allowOrigins := buildOriginMap(cfg.CORSAllowOrigins)
	allowAllOrigins := len(cfg.CORSAllowOrigins) == 1 && cfg.CORSAllowOrigins[0] == "*"
	allowMethods := strings.Join(cfg.CORSAllowMethods, ", ")
	allowMethodsMap := buildMethodMap(cfg.CORSAllowMethods)
	allowHeaders := strings.Join(cfg.CORSAllowHeaders, ", ")
	exposeHeaders := strings.Join(cfg.CORSExposeHeaders, ", ")
	maxAge := strconv.Itoa(cfg.CORSMaxAge)

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Skip if no origin (same-origin request)
		if origin == "" {
			c.Next()
			return
		}

		// Validate Origin
		if allowAllOrigins {
			if cfg.CORSAllowCredentials {
				c.Header("Access-Control-Allow-Origin", origin)
			} else {
				c.Header("Access-Control-Allow-Origin", "*")
			}
		} else {
			if isOriginAllowed(origin, allowOrigins) {
				c.Header("Access-Control-Allow-Origin", origin)
			} else {
				if c.Request.Method == http.MethodOptions {
					c.AbortWithStatus(http.StatusForbidden)
					return
				}
				utils.ResponseForbidden(c, "Origin not allowed")
				return
			}
		}

		// Vary header is important for caching
		c.Header("Vary", "Origin")

		// Set credentials header
		if cfg.CORSAllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		// Handle Preflight Request (OPTIONS)
		if c.Request.Method == http.MethodOptions {
			requestedMethod := c.Request.Header.Get("Access-Control-Request-Method")

			// Validate requested method against allowed methods
			if requestedMethod != "" && !allowMethodsMap[requestedMethod] {
				utils.ResponseForbidden(c, "Method "+requestedMethod+" not allowed")
				return
			}

			// Preflight-specific headers
			if allowMethods != "" {
				c.Header("Access-Control-Allow-Methods", allowMethods)
			}
			if allowHeaders != "" {
				c.Header("Access-Control-Allow-Headers", allowHeaders)
			}
			if cfg.CORSMaxAge > 0 {
				c.Header("Access-Control-Max-Age", maxAge)
			}

			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		// Validate actual request method
		if !allowMethodsMap[c.Request.Method] {
			utils.ResponseMethodNotAllowed(c, "Method "+c.Request.Method+" not allowed")
			return
		}

		// Set expose headers
		if exposeHeaders != "" {
			c.Header("Access-Control-Expose-Headers", exposeHeaders)
		}

		c.Next()
	}
}

// buildOriginMap creates a map for O(1) origin lookup
func buildOriginMap(origins []string) map[string]bool {
	m := make(map[string]bool, len(origins))
	for _, origin := range origins {
		m[origin] = true
	}
	return m
}

// buildMethodMap creates a map for O(1) method lookup
func buildMethodMap(methods []string) map[string]bool {
	m := make(map[string]bool, len(methods)+1)
	for _, method := range methods {
		m[strings.ToUpper(method)] = true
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
