package container

import (
	"go-onion-boilerplate/internal/repository/redis"
	"go-onion-boilerplate/pkg/crypto"
	"go-onion-boilerplate/pkg/jwt"
	"go-onion-boilerplate/pkg/utils"
)

// ServiceContainer - hanya business services
type ServiceContainer struct {
	JWT       jwt.JWTService
	Crypto    crypto.HashService
	Cache     redis.RedisCache
	Validator *utils.Validator
	Binder    *utils.Binder
}

func newServiceContainer(infra *InfraContainer) *ServiceContainer {
	validator := utils.NewValidator()

	return &ServiceContainer{
		JWT:       jwt.NewJWTService(infra.Config.JWT),
		Crypto:    crypto.NewHashService(),
		Cache:     redis.NewRedisCache(infra.Redis),
		Validator: validator,
		Binder:    utils.NewBinder(validator),
	}
}
