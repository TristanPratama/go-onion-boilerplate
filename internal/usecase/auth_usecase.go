package usecase

import (
	"context"
	"errors"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/repository/redis"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/crypto"
	"go-onion-boilerplate/pkg/jwt"

	"gorm.io/gorm"
)

type authUsecase struct {
	userRepo domain.UserRepository
	cache    redis.RedisCache
	crypto   crypto.HashService
	jwtSvc   jwt.JWTService
}

func NewAuthUsecase(userRepo domain.UserRepository, cache redis.RedisCache, crypto crypto.HashService, jwtSvc jwt.JWTService) *authUsecase {
	return &authUsecase{
		userRepo: userRepo,
		cache:    cache,
		crypto:   crypto,
		jwtSvc:   jwtSvc,
	}
}

func (u *authUsecase) SignUp(ctx context.Context, request *request.SignUpReq) error {
	existingUser, err := u.userRepo.FindByEmail(ctx, request.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	if existingUser != nil {
		return errors.New("user with the given email already exists")
	}

	hashedPassword, err := u.crypto.CreatePasswordHash(ctx, request.Password)
	if err != nil {
		return err
	}

	_, err = u.userRepo.Create(ctx, &domain.User{
		Email:    request.Email,
		Password: hashedPassword,
	})
	if err != nil {
		return err
	}

	return nil
}

func (u *authUsecase) SignIn(ctx context.Context, request *request.SignInReq) (string, error) {
	user, err := u.userRepo.FindByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("user not found")
		}

		return "", err
	}

	if !u.crypto.ValidatePassword(ctx, user.Password, request.Password) {
		return "", errors.New("invalid password")
	}

	accessToken, err := u.jwtSvc.GenerateToken(ctx, user.ID, user.Email)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}
