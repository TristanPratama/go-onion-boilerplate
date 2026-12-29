package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"go-onion-boilerplate/internal/domain"

	"go-onion-boilerplate/pkg/crypto"
	"go-onion-boilerplate/pkg/utils/constant"
	"time"
)

type UserCache interface {
	Get(context.Context, string) (string, error)
	Set(context.Context, string, string, time.Duration) error
	Delete(context.Context, string) error
}
type userUsecase struct {
	userRepo domain.UserRepository
	cache    UserCache
	crypto   crypto.HashService
}

func NewUserUsecase(userRepo domain.UserRepository, cache UserCache, crypto crypto.HashService) *userUsecase {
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
	if err = uc.cache.Delete(ctx, fmt.Sprintf(constant.CacheUserKey, user.ID)); err != nil {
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
	if err := uc.cache.Delete(ctx, fmt.Sprintf(constant.CacheUserKey, user.ID)); err != nil {
		return err
	}

	return nil
}

func (uc *userUsecase) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	// Try cache first
	if cached, err := uc.cache.Get(ctx, fmt.Sprintf(constant.CacheUserKey, id)); err == nil {
		var user domain.User
		if json.Unmarshal([]byte(cached), &user) == nil {
			return &user, nil
		}
	}

	user, err := uc.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if data, err := json.Marshal(user); err == nil {
		_ = uc.cache.Set(ctx, fmt.Sprintf(constant.CacheUserKey, id), string(data), 10*time.Minute)
	}

	return user, nil
}

func (uc *userUsecase) FindAll(ctx context.Context) ([]domain.User, error) {
	return uc.userRepo.FindAll(ctx)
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
	if err := uc.cache.Delete(ctx, fmt.Sprintf(constant.CacheUserKey, id)); err != nil {
		return err
	}

	return nil
}
