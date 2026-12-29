package redis

import (
	"context"
	"fmt"
	"go-onion-boilerplate/config"

	"github.com/redis/go-redis/v9"
)

// NewCache will create new cache instance
func NewCache(cfg config.Redis) (client *redis.Client, err error) {
	client = redis.NewClient(&redis.Options{
		ContextTimeoutEnabled: true, Addr: cfg.Addr,
		Password: cfg.Password,
	})

	if _, err = client.Ping(context.Background()).Result(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return client, nil
}
