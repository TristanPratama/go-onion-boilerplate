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
	log := logger.New(cfg.Level)

	pgsql, err := postgres.New(cfg.Postgres, cfg.Mode, postgres.MaxPoolSize(cfg.PoolMax))
	if err != nil {
		log.Fatal(fmt.Errorf("app - Run - Infra - postgres.New: %w", err))
		return nil, err
	}

	var redisClient *redis.Client
	if cfg.Redis.Enabled {
		redisClient, err = redisCache.NewCache(cfg.Redis)
		if err != nil {
			pgsql.Close()
			return nil, fmt.Errorf("redis initialization: %w", err)
		}
	}
	return &InfraContainer{
		Config: cfg,
		Logger: log,
		DB:     pgsql.DB,
		Redis:  redisClient,
	}, nil
}

func (i *InfraContainer) Close() error {
	var closeErr error

	if i.DB != nil {
		if sqlDB, err := i.DB.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				closeErr = fmt.Errorf("postgres close: %w", err)
			}
		}
	}

	if i.Redis != nil {
		if err := i.Redis.Close(); err != nil {
			if closeErr != nil {
				closeErr = fmt.Errorf("%v; redis close: %w", closeErr, err)
			} else {
				closeErr = fmt.Errorf("redis close: %w", err)
			}
		}
	}

	return closeErr
}
