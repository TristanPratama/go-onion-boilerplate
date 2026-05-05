package redis_test

import (
	"context"
	"log"
	"testing"
	"time"

	rediscache "go-onion-boilerplate/internal/repository/redis"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func SetupRedis() rediscache.RedisCache {
	mr, err := miniredis.Run()
	if err != nil {
		log.Fatalf("an error '%s' was not expected when opening a stub redis connection", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	redisRepository := rediscache.NewRedisCache(client)
	return redisRepository
}

func TestSet(t *testing.T) {
	ctx := context.Background()
	redisRepository := SetupRedis()
	err := redisRepository.Set(ctx, "ping", "pong", time.Duration(0))
	assert.NoError(t, err)
}

func TestGet(t *testing.T) {
	ctx := context.Background()
	redisRepository := SetupRedis()
	key, val, exp := "ping", "pong", time.Duration(0)

	value, err := redisRepository.Get(ctx, key)
	assert.NotNil(t, err)
	assert.Equal(t, value, "")

	err = redisRepository.Set(ctx, key, val, exp)
	assert.NoError(t, err)

	value, err = redisRepository.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, value, val)
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	redisRepository := SetupRedis()
	key, val, exp := "ping", "pong", time.Duration(0)
	assert.NoError(t, redisRepository.Set(ctx, key, val, exp))

	err := redisRepository.Delete(ctx, key)
	require.NoError(t, err)
	value, err := redisRepository.Get(ctx, key)
	assert.NotNil(t, err)
	assert.Equal(t, value, "")
}
