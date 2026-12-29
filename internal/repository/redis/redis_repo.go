package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache represent the redis cache interface
type RedisCache interface {
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

type redisCache struct {
	client *redis.Client
}

// NewRedisRepository will create an object that represent the RedisCache interface
func NewRedisCache(client *redis.Client) RedisCache {
	return &redisCache{
		client: client,
	}
}

// Get retrieves a value by key from Redis cache
func (r *redisCache) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Set stores a key-value pair in Redis cache with the specified TTL
func (r *redisCache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// Delete removes a key from Redis cache
func (r *redisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// NoCache disables user caching in deployments without Redis.
type NoCache struct{}

func (NoCache) Get(context.Context, string) (string, error)              { return "", redis.Nil }
func (NoCache) Set(context.Context, string, string, time.Duration) error { return nil }
func (NoCache) Delete(context.Context, string) error                     { return nil }
