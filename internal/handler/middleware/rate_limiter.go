package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
	sredis "github.com/ulule/limiter/v3/drivers/store/redis"

	"go-onion-boilerplate/config"
)

// SetupRateLimiter configures rate limiting based on environment
// Uses Redis for distributed rate limiting if available, falls back to in-memory
func SetupRateLimiter(redisClient *redis.Client, cfg config.HTTP) gin.HandlerFunc {
	if !cfg.RateLimitEnabled {
		return func(c *gin.Context) { c.Next() }
	}

	store := limiter.Store(memory.NewStoreWithOptions(limiter.StoreOptions{Prefix: "ratelimit"}))
	if redisClient != nil {
		if redisStore, err := sredis.NewStoreWithOptions(redisClient, limiter.StoreOptions{Prefix: "ratelimit"}); err == nil {
			store = redisStore
		}
	}

	rateLimitPeriod, _ := time.ParseDuration(cfg.RateLimitPeriod)

	rate := limiter.Rate{
		Period: rateLimitPeriod,
		Limit:  int64(cfg.RateLimitRequests),
	}

	rateLimiter := limiter.New(store, rate)

	return mgin.NewMiddleware(rateLimiter, mgin.WithKeyGetter(func(c *gin.Context) string {
		return c.ClientIP()
	}))
}
