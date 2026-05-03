package domain

import (
	"context"
	"go-onion-boilerplate/internal/transport/request"
)

// AuthUsecase defines authentication usecase methods
type AuthUsecase interface {
	SignUp(ctx context.Context, request *request.SignUpReq) error
	SignIn(ctx context.Context, request *request.SignInReq) (string, error)
}
