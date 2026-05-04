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

		if shouldSkipLogging(path, method, skipPaths, skipMethods) {
			c.Next()
			return
		}

		start := time.Now()
		requestID := ensureRequestID(c)

		defer recoverWithLog(c, l, requestID, method, path)
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		if !shouldLogRequest(status, latency, cfg.SlowRequestThreshold) {
			return
		}

		fields := buildLogFields(c, requestID, method, path, status, latency, cfg.SlowRequestThreshold)
		logRequest(l, status, latency, cfg.SlowRequestThreshold, fields)
	}
}

func shouldSkipLogging(path, method string, skipPaths, skipMethods map[string]bool) bool {
	if shouldSkipPath(path, skipPaths) {
		return true
	}

	return skipMethods[method]
}

func ensureRequestID(c *gin.Context) string {
	requestID := c.GetHeader(RequestIDHeader)
	if requestID == "" {
		requestID = uuid.New().String()
	}

	c.Header(RequestIDHeader, requestID)
	c.Set("request_id", requestID)
	return requestID
}

func recoverWithLog(c *gin.Context, l logger.Interface, requestID, method, path string) {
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
}

func shouldLogRequest(status int, latency time.Duration, slowThreshold time.Duration) bool {
	if status >= 400 {
		return true
	}

	return latency > slowThreshold
}

func buildLogFields(c *gin.Context, requestID, method, path string, status int, latency time.Duration, slowThreshold time.Duration) []interface{} {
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

	fields = appendContentMeta(fields, c)
	fields = appendGinErrors(fields, c)
	fields = appendUserContext(fields, c)
	fields = appendSlowFlag(fields, latency, slowThreshold)

	return fields
}

func appendContentMeta(fields []interface{}, c *gin.Context) []interface{} {
	if contentType := c.Request.Header.Get("Content-Type"); contentType != "" {
		fields = append(fields, "content_type", contentType)
	}

	if c.Request.ContentLength > 0 {
		fields = append(fields, "content_length", c.Request.ContentLength)
	}

	return fields
}

func appendGinErrors(fields []interface{}, c *gin.Context) []interface{} {
	if len(c.Errors) > 0 {
		fields = append(fields, "errors", c.Errors.String())
	}

	return fields
}

func appendUserContext(fields []interface{}, c *gin.Context) []interface{} {
	if userID, exists := c.Get("user_id"); exists {
		fields = append(fields, "user_id", userID)
	}

	return fields
}

func appendSlowFlag(fields []interface{}, latency time.Duration, slowThreshold time.Duration) []interface{} {
	if latency > slowThreshold {
		fields = append(fields, "slow_request", true)
	}

	return fields
}

func logRequest(l logger.Interface, status int, latency time.Duration, slowThreshold time.Duration, fields []interface{}) {
	switch {
	case status >= 500:
		l.Error("HTTP Request - Server Error", fields...)
	case status >= 400:
		l.Warn("HTTP Request - Client Error", fields...)
	case latency > slowThreshold:
		l.Warn("HTTP Request - Slow Request", fields...)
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
