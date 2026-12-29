package usecase_test

import (
	"context"
	"go-onion-boilerplate/internal/testutil"
	"testing"
	"time"

	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/mocks"

	"go-onion-boilerplate/internal/usecase"

	"go-onion-boilerplate/pkg/utils/constant"

	"github.com/stretchr/testify/mock"
)

type authDeps struct {
	userRepo *mocks.UserRepository

	hashSvc *mocks.HashService
	jwtSvc  *mocks.JWTService
}

func newAuthDeps(t *testing.T) *authDeps {
	t.Helper()
	return &authDeps{
		userRepo: mocks.NewUserRepository(t),

		hashSvc: mocks.NewHashService(t),
		jwtSvc:  mocks.NewJWTService(t),
	}
}

func TestAuthUsecase_SignUp(t *testing.T) {
	t.Parallel()

	newReq := func() *domain.SignUpInput {
		return &domain.SignUpInput{
			Email:    "sample@mail.com",
			Password: "12345678",
		}
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*authDeps]{
		{
			Name: "success",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return((*domain.User)(nil), domain.ErrNotFound).Once()
				d.hashSvc.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashed", nil).Once()
				d.userRepo.On("Create", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
					return u != nil && u.Email == newReq().Email && u.Password == "hashed"
				})).Return(&domain.User{ID: 1, Email: newReq().Email, Password: "hashed"}, nil).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				return usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignUp(ctx, newReq())
			},
		},
		{
			Name: "email already exists",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return(&domain.User{ID: 1, Email: newReq().Email}, nil).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				return usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignUp(ctx, newReq())
			},
			WantErrContains: "already exists",
		},
		{
			Name: "find by email unexpected error",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return((*domain.User)(nil), constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				return usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignUp(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "create password hash error",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return((*domain.User)(nil), domain.ErrNotFound).Once()
				d.hashSvc.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("", constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				return usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignUp(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "create user error",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return((*domain.User)(nil), domain.ErrNotFound).Once()
				d.hashSvc.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashed", nil).Once()
				d.userRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return((*domain.User)(nil), constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				return usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignUp(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newAuthDeps)
}

func TestAuthUC_SignIn(t *testing.T) {
	t.Parallel()

	mockUser := &domain.User{
		ID:        1,
		Email:     "sample@mail.com",
		Password:  "hashed-password",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	newReq := func() *domain.SignInInput {
		return &domain.SignInInput{
			Email:    "sample@mail.com",
			Password: "12345678",
		}
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*authDeps]{
		{
			Name: "success",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return(mockUser, nil).Once()
				d.hashSvc.On("ValidatePassword", mock.Anything, mockUser.Password, newReq().Password).Return(true).Once()
				d.jwtSvc.On("GenerateToken", mock.Anything, mockUser.ID, mockUser.Email).Return("accessToken", nil).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				_, err := usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignIn(ctx, newReq())
				return err
			},
		},
		{
			Name: "invalid credentials",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return(mockUser, nil).Once()
				d.hashSvc.On("ValidatePassword", mock.Anything, mockUser.Password, newReq().Password).Return(false).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				_, err := usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignIn(ctx, newReq())
				return err
			},
			WantErrContains: "invalid credentials",
		},
		{
			Name: "find by email unexpected error",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return((*domain.User)(nil), constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				_, err := usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignIn(ctx, newReq())
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "generate token error",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return(mockUser, nil).Once()
				d.hashSvc.On("ValidatePassword", mock.Anything, mockUser.Password, newReq().Password).Return(true).Once()
				d.jwtSvc.On("GenerateToken", mock.Anything, mockUser.ID, mockUser.Email).Return("", constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				_, err := usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignIn(ctx, newReq())
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "invalid credentials",
			Setup: func(d *authDeps) {
				d.userRepo.On("FindByEmail", mock.Anything, newReq().Email).Return((*domain.User)(nil), domain.ErrNotFound).Once()
			},
			Exec: func(ctx context.Context, d *authDeps) error {
				_, err := usecase.NewAuthUsecase(d.userRepo, d.hashSvc, d.jwtSvc).SignIn(ctx, newReq())
				return err
			},
			WantErrContains: "invalid credentials",
		},
	}, newAuthDeps)
}
