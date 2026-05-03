package container

import (
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/repository/gorm"
	"go-onion-boilerplate/internal/usecase"
)

type UsecaseContainer struct {
	AuthUC domain.AuthUsecase
	UserUC domain.UserUsecase
	TodoUC domain.TodoUsecase
}

func newUsecaseContainer(infra *InfraContainer, services *ServiceContainer) *UsecaseContainer {
	// Repositories
	userRepo := gorm.NewUserRepo(infra.DB)
	// todoRepo := gorm.NewTodoRepo(infra.DB)

	// Use Cases
	authUC := usecase.NewAuthUsecase(userRepo, services.Cache, services.Crypto, services.JWT)
	userUC := usecase.NewUserUsecase(userRepo, services.Cache, services.Crypto)
	// todoUC := usecase.NewTodoUsecase(todoRepo, services.Cache)

	return &UsecaseContainer{
		AuthUC: authUC,
		UserUC: userUC,
		// TodoUC: todoUC,
	}
}
