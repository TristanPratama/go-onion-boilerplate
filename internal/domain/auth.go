package domain

import (
	"context"
)

type SignUpInput struct{ Email, Password string }
type SignInInput struct{ Email, Password string }

// AuthUsecase defines authentication usecase methods
type AuthUsecase interface {
	SignUp(ctx context.Context, request *SignUpInput) error
	SignIn(ctx context.Context, request *SignInInput) (string, error)
}
