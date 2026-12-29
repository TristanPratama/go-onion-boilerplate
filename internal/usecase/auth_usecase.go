package usecase

import (
	"context"
	"errors"
	"go-onion-boilerplate/internal/domain"

	"go-onion-boilerplate/pkg/crypto"
	"go-onion-boilerplate/pkg/jwt"
)

type authUsecase struct {
	userRepo domain.UserRepository

	crypto crypto.HashService
	jwtSvc jwt.JWTService
}

func NewAuthUsecase(userRepo domain.UserRepository, crypto crypto.HashService, jwtSvc jwt.JWTService) *authUsecase {
	return &authUsecase{
		userRepo: userRepo,

		crypto: crypto,
		jwtSvc: jwtSvc,
	}
}

func (u *authUsecase) SignUp(ctx context.Context, request *domain.SignUpInput) error {
	existingUser, err := u.userRepo.FindByEmail(ctx, request.Email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}

	if existingUser != nil {
		return domain.ErrConflict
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

func (u *authUsecase) SignIn(ctx context.Context, request *domain.SignInInput) (string, error) {
	user, err := u.userRepo.FindByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", domain.ErrUnauthorized
		}

		return "", err
	}

	if !u.crypto.ValidatePassword(ctx, user.Password, request.Password) {
		return "", domain.ErrUnauthorized
	}

	accessToken, err := u.jwtSvc.GenerateToken(ctx, user.ID, user.Email)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}
