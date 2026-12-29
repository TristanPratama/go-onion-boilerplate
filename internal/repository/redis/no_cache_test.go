package redis_test

import (
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	repo "go-onion-boilerplate/internal/repository/redis"
	"testing"
)

func TestNoCache(t *testing.T) {
	var cache repo.NoCache
	require.NoError(t, cache.Set(t.Context(), "id", "data", 0))
	value, err := cache.Get(t.Context(), "id")
	require.ErrorIs(t, err, redis.Nil)
	require.Empty(t, value)
	require.NoError(t, cache.Delete(t.Context(), "id"))
}
