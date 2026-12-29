package routes

import (
	"context"
	"github.com/gin-gonic/gin"
	"go-onion-boilerplate/internal/container"
	"go-onion-boilerplate/pkg/utils"
	"time"
)

func readiness(infra *container.InfraContainer) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		db, err := infra.DB.DB()
		if err != nil || db.PingContext(ctx) != nil || (infra.Config.Redis.Enabled && (infra.Redis == nil || infra.Redis.Ping(ctx).Err() != nil)) {
			utils.ResponseError(c, 503, "not ready", nil)
			return
		}
		utils.ResponseSuccessWithMessage(c, "ready", nil)
	}
}
