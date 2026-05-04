package helper

import (
	"strings"

	"github.com/gin-gonic/gin"
)

func ToMap(slice []string) map[string]bool {
	m := make(map[string]bool, len(slice))
	for _, s := range slice {
		m[s] = true
	}
	return m
}

func ToLowerMap(slice []string) map[string]bool {
	m := make(map[string]bool, len(slice))
	for _, s := range slice {
		m[strings.ToLower(s)] = true
	}
	return m
}

func BoolPtr(v bool) *bool {
	return &v
}

// Helps retrieve user ID from context
func GetUserID(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	id, ok := userID.(uint64)
	return id, ok
}

// Helps retrieve user email from context
func GetUserEmail(c *gin.Context) (string, bool) {
	email, exists := c.Get("email")
	if !exists {
		return "", false
	}

	e, ok := email.(string)
	return e, ok
}

// Helps retrieve user ID from context or panics
func MustGetUserID(c *gin.Context) uint64 {
	userID, ok := GetUserID(c)
	if !ok {
		panic("user_id not found in context")
	}

	return userID
}
