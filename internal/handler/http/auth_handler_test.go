package http_test

import (
	"context"
	"errors"
	"go-onion-boilerplate/internal/domain"
	delivery "go-onion-boilerplate/internal/handler/http"
	"go-onion-boilerplate/internal/mocks"
	"go-onion-boilerplate/internal/testutil"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/utils"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type authHandlerDeps struct {
	authUC *mocks.AuthUsecase
	binder *utils.Binder
	logger *mocks.Interface

	httpCode int
	resp     utils.Response
}

func newAuthHandlerDeps(t *testing.T) *authHandlerDeps {
	t.Helper()
	return &authHandlerDeps{
		authUC: mocks.NewAuthUsecase(t),
		binder: utils.NewBinder(utils.NewValidator()),
		logger: mocks.NewInterface(t),
	}
}

func TestAuthHandler_SignUp(t *testing.T) {
	t.Parallel()

	newReq := func() request.SignUpReq {
		return request.SignUpReq{
			Email:    "sample@mail.com",
			Password: "Pass1234",
		}
	}

	testutil.RunStepCases(t, []testutil.TestStepCase[*authHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *authHandlerDeps) {
				d.authUC.On("SignUp", mock.Anything, mock.MatchedBy(func(r *domain.SignUpInput) bool {
					return r != nil && r.Email == newReq().Email && r.Password == newReq().Password
				})).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signup", newReq(), h.SignUp)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				invalid := map[string]any{"email": "sample@mail.com"}
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signup", invalid, h.SignUp)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
				require.Equal(t, "validation_error", d.resp.Message)
				require.NotNil(t, d.resp.Errors)
			},
		},
		{
			Name: "email-conflict",
			Setup: func(d *authHandlerDeps) {
				d.authUC.On("SignUp", mock.Anything, mock.Anything).Return(domain.ErrConflict).Once()
			},
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signup", newReq(), h.SignUp)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusConflict, d.httpCode)
			},
		}, {
			Name: "error-usecase",
			Setup: func(d *authHandlerDeps) {
				d.authUC.On("SignUp", mock.Anything, mock.AnythingOfType("*domain.SignUpInput")).
					Return(errors.New("unexpected error")).Once()
			},
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signup", newReq(), h.SignUp)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
			},
		},
	}, newAuthHandlerDeps)
}

func TestAuthHandler_SignIn(t *testing.T) {
	t.Parallel()

	newReq := func() request.SignInReq {
		return request.SignInReq{
			Email:    "sample@mail.com",
			Password: "12345678",
		}
	}

	testutil.RunStepCases(t, []testutil.TestStepCase[*authHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *authHandlerDeps) {
				d.authUC.On("SignIn", mock.Anything, mock.MatchedBy(func(r *domain.SignInInput) bool {
					return r != nil && r.Email == newReq().Email && r.Password == newReq().Password
				})).Return("accessToken", nil).Once()
			},
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signin", newReq(), h.SignIn)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)

				data, ok := d.resp.Data.(map[string]interface{})
				require.True(t, ok)
				require.Equal(t, "accessToken", data["token"])
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				invalid := map[string]any{"email": "sample@mail.com"}
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signin", invalid, h.SignIn)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
				require.Equal(t, "validation_error", d.resp.Message)
				require.NotNil(t, d.resp.Errors)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *authHandlerDeps) {
				d.authUC.On("SignIn", mock.Anything, mock.MatchedBy(func(r *domain.SignInInput) bool {
					return r != nil && r.Email == newReq().Email && r.Password == newReq().Password
				})).Return("", errors.New("unexpected error")).Once()
			},
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signin", newReq(), h.SignIn)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
			},
		},
		{
			Name: "error-invalid-password",
			Setup: func(d *authHandlerDeps) {
				d.authUC.On("SignIn", mock.Anything, mock.MatchedBy(func(r *domain.SignInInput) bool {
					return r != nil && r.Email == newReq().Email && r.Password == newReq().Password
				})).Return("", domain.ErrUnauthorized).Once()
			},
			Exec: func(ctx context.Context, d *authHandlerDeps) error {
				h := delivery.NewAuthHandler(d.authUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/signin", newReq(), h.SignIn)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *authHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
	}, newAuthHandlerDeps)
}
