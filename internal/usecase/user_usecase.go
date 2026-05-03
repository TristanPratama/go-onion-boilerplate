package usecase

import (
	"context"
	"encoding/json"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/repository/redis"
	"go-onion-boilerplate/pkg/crypto"
	"go-onion-boilerplate/pkg/utils/constant"
	"time"
)

type userUsecase struct {
	userRepo domain.UserRepository
	cache    redis.RedisCache
	crypto   crypto.HashService
}

func NewUserUsecase(userRepo domain.UserRepository, cache redis.RedisCache, crypto crypto.HashService) *userUsecase {
	return &userUsecase{
		userRepo: userRepo,
		cache:    cache,
		crypto:   crypto,
	}
}

func (uc *userUsecase) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	hashPassword, err := uc.crypto.CreatePasswordHash(ctx, user.Password)
	if err != nil {
		return nil, err
	}

	// Set hashed password
	user.Password = hashPassword

	user, err = uc.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	// Invalidate users cache
	if err = uc.cache.Delete(ctx, constant.Users); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *userUsecase) Update(ctx context.Context, user *domain.User) error {
	if user.Password != "" {
		hashPassword, err := uc.crypto.CreatePasswordHash(ctx, user.Password)
		if err != nil {
			return err
		}
		user.Password = hashPassword
	}

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// Invalidate users cache
	if err := uc.cache.Delete(ctx, constant.Users); err != nil {
		return err
	}

	return nil
}

func (uc *userUsecase) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	return uc.userRepo.FindByID(ctx, id)
}

func (uc *userUsecase) FindAll(ctx context.Context) ([]domain.User, error) {
	// Try cache first
	if cached, err := uc.cache.Get(ctx, constant.Users); err == nil {
		var users []domain.User
		if json.Unmarshal([]byte(cached), &users) == nil {
			return users, nil
		}
	}

	// Cache miss, get from database
	users, err := uc.userRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if data, err := json.Marshal(users); err == nil {
		_ = uc.cache.Set(ctx, constant.Users, string(data), 10*time.Minute)
	}

	return users, nil
}

func (uc *userUsecase) List(ctx context.Context, page int, limit int, keyword, sort, order string) (*domain.PaginationResult, error) {
	pagination := domain.NewPagination(page, limit, keyword, sort, order, nil)

	result, err := uc.userRepo.List(ctx, pagination)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (uc *userUsecase) Delete(ctx context.Context, id int64) error {
	_, err := uc.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := uc.userRepo.Delete(ctx, id); err != nil {
		return err
	}

	// Invalidate users cache
	if err := uc.cache.Delete(ctx, constant.Users); err != nil {
		return err
	}

	return nil
}
