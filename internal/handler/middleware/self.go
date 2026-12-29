package middleware

import (
	"github.com/gin-gonic/gin"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/helper"
	"strconv"
)

func SelfOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := helper.GetUserID(c)
		if !ok || strconv.FormatUint(id, 10) != c.Param("id") {
			utils.ResponseNotFound(c, "not found")
			c.Abort()
		}
	}
}
