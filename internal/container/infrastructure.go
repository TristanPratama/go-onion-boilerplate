package container

import (
	"fmt"

	"go-onion-boilerplate/config"
	"go-onion-boilerplate/pkg/logger"
	"go-onion-boilerplate/pkg/postgres"
	redisCache "go-onion-boilerplate/pkg/redis"

	"github.com/redis/go-redis/v9"

	"gorm.io/gorm"
)

type InfraContainer struct {
	Config *config.Config
	Logger logger.Interface
	DB     *gorm.DB
	Redis  *redis.Client
}

func newInfraContainer(cfg *config.Config) (*InfraContainer, error) {
	log := logger.New(cfg.Log.Level)

	pgsql, err := postgres.New(cfg.Postgres, postgres.MaxPoolSize(cfg.Postgres.PoolMax))
	if err != nil {
		log.Fatal(fmt.Errorf("app - Run - Infra - postgres.New: %w", err))
	}
	defer pgsql.Close()

	redisClient, err := redisCache.NewCache(cfg.Redis)
	if err != nil {
		log.Fatal(fmt.Errorf("app - Run - Infra - cache.NewCache: %w", err))
	}
	defer redisClient.Close()

	return &InfraContainer{
		Config: cfg,
		Logger: log,
		DB:     pgsql.DB,
		Redis:  redisClient,
	}, nil
}
