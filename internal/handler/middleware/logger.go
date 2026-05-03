package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/helper"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const RequestIDHeader = "X-Request-Id"

// LoggerConfig holds logger middleware configuration
type LoggerConfig struct {
	SkipPaths            []string      // SkipPaths - paths to skip logging entirely
	SkipMethods          []string      // SkipMethods - methods to skip logging
	SlowRequestThreshold time.Duration // SlowRequestThreshold - log warning if request exceeds this duration
}

// DefaultLoggerConfig returns sensible defaults
func DefaultLoggerConfig() LoggerConfig {
	return LoggerConfig{
		SkipPaths:            []string{"/healthz", "/metrics", "/swagger", "/favicon.ico"},
		SkipMethods:          []string{http.MethodOptions, http.MethodHead, http.MethodPatch},
		SlowRequestThreshold: 10 * time.Second,
	}
}

// LoggerMiddleware creates a zero-body-read logger middleware
func LoggerMiddleware(l logger.Interface) gin.HandlerFunc {
	return LoggerMiddlewareWithConfig(l, DefaultLoggerConfig())
}

// LoggerMiddlewareWithConfig creates logger middleware with custom config
func LoggerMiddlewareWithConfig(l logger.Interface, cfg LoggerConfig) gin.HandlerFunc {
	skipPaths := helper.ToMap(cfg.SkipPaths)
	skipMethods := helper.ToMap(cfg.SkipMethods)

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method

		// Skip certain paths and methods
		if shouldSkipPath(path, skipPaths) || skipMethods[method] {
			c.Next()
			return
		}

		start := time.Now()

		// Add traceability - request_id
		requestID := c.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Header(RequestIDHeader, requestID)
		c.Set("request_id", requestID)

		// Recovery with logging (NO body reading!)
		defer func() {
			if err := recover(); err != nil {
				l.Error("PANIC RECOVERED",
					"request_id", requestID,
					"error", fmt.Sprintf("%v", err),
					"method", method,
					"path", path,
					"ip", c.ClientIP(),
					"user_agent", c.Request.UserAgent(),
					"stack", string(debug.Stack()),
				)
				utils.ResponseInternalServerError(c, "Internal server error")
				c.Abort()
			}
		}()

		c.Next()

		// Execution telemetry
		latency := time.Since(start)
		status := c.Writer.Status()

		// Only log errors (4xx, 5xx) and slow requests (skip successful fast requests)
		if status < 400 && latency <= cfg.SlowRequestThreshold {
			return
		}

		// Build log fields
		fields := []interface{}{
			"request_id", requestID,
			"method", method,
			"path", path,
			"status", status,
			"latency_ms", latency.Milliseconds(),
			"ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
			"response_size", c.Writer.Size(),
		}

		// Add content metadata (not body!)
		if contentType := c.Request.Header.Get("Content-Type"); contentType != "" {
			fields = append(fields, "content_type", contentType)
		}
		if c.Request.ContentLength > 0 {
			fields = append(fields, "content_length", c.Request.ContentLength)
		}

		// Add gin errors if any
		if len(c.Errors) > 0 {
			fields = append(fields, "errors", c.Errors.String())
		}

		// Add user context if available
		if userID, exists := c.Get("user_id"); exists {
			fields = append(fields, "user_id", userID)
		}

		// Add slow request flag
		if latency > cfg.SlowRequestThreshold {
			fields = append(fields, "slow_request", true)
		}

		// Log based on status
		switch {
		case status >= 500:
			l.Error("HTTP Request - Server Error", fields...)
		case status >= 400:
			l.Warn("HTTP Request - Client Error", fields...)
		case latency > cfg.SlowRequestThreshold:
			l.Warn("HTTP Request - Slow Request", fields...)
		}
	}
}

// Helper functions
func shouldSkipPath(path string, skipPaths map[string]bool) bool {
	if skipPaths[path] {
		return true
	}
	for skip := range skipPaths {
		if strings.HasPrefix(path, skip) {
			return true
		}
	}
	return false
}
