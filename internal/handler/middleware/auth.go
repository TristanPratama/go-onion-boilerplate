package middleware

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"go-onion-boilerplate/pkg/jwt"
	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/constant"
)

// AuthMiddleware validates JWT token and sets user info in context
func AuthMiddleware(jwtService jwt.JWTService, l logger.Interface) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			l.Warn("Missing authorization header", "path", c.Request.URL.Path)
			utils.ResponseUnauthorized(c, "Missing authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			l.Warn("Invalid authorization header format", "path", c.Request.URL.Path)
			utils.ResponseUnauthorized(c, "Invalid authorization header format")
			return
		}

		tokenString := parts[1]
		claims, err := jwtService.ValidateToken(c.Request.Context(), tokenString)
		if err != nil {
			if errors.Is(err, constant.ErrExpiredToken) {
				l.Warn("Token expired", "path", c.Request.URL.Path)
				utils.ResponseUnauthorized(c, "Token has expired")
			} else {
				l.Warn("Invalid token", "error", err.Error(), "path", c.Request.URL.Path)
				utils.ResponseUnauthorized(c, "Invalid token")
			}
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)

		l.Debug("User authenticated",
			"user_id", claims.UserID,
			"email", claims.Email,
			"path", c.Request.URL.Path,
		)

		c.Next()
	}
}

// GetUserID retrieves user ID from context
func GetUserID(c *gin.Context) (int64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	id, ok := userID.(int64)
	return id, ok
}

// GetUserEmail retrieves user email from context
func GetUserEmail(c *gin.Context) (string, bool) {
	email, exists := c.Get("email")
	if !exists {
		return "", false
	}
	e, ok := email.(string)
	return e, ok
}

// MustGetUserID retrieves user ID from context or panics
func MustGetUserID(c *gin.Context) int64 {
	userID, ok := GetUserID(c)
	if !ok {
		panic("user_id not found in context")
	}
	return userID
}
