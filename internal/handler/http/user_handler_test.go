package http_test

import (
	"context"
	"go-onion-boilerplate/internal/domain"
	delivery "go-onion-boilerplate/internal/handler/http"
	"go-onion-boilerplate/internal/mocks"
	"go-onion-boilerplate/internal/testutil"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/constant"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type userHandlerDeps struct {
	userUC   *mocks.UserUsecase
	binder   *utils.Binder
	logger   *mocks.Interface
	httpCode int
	resp     utils.Response
}

func newUserHandlerDeps(t *testing.T) *userHandlerDeps {
	t.Helper()
	return &userHandlerDeps{
		userUC: mocks.NewUserUsecase(t),
		binder: utils.NewBinder(utils.NewValidator()),
		logger: mocks.NewInterface(t),
	}
}

func TestUserHandler_Create(t *testing.T) {
	t.Parallel()
	newReq := func() request.CreateUserReq {
		return request.CreateUserReq{
			Email:    "john.doe@example.com",
			Password: "Password123",
		}
	}

	testutil.RunStepCases(t, []testutil.TestStepCase[*userHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("Create", mock.Anything, mock.MatchedBy(func(user *domain.User) bool {
					return user != nil &&
						user.Email == newReq().Email &&
						user.Password == newReq().Password
				})).Return(&domain.User{ID: 1, Email: newReq().Email}, nil).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/users", newReq(), h.Create, nil)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, d.httpCode)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("Create", mock.Anything, mock.MatchedBy(func(user *domain.User) bool {
					return user != nil && user.Email == newReq().Email
				})).
					Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/users", newReq(), h.Create, nil)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
				require.Equal(t, "internal server error", d.resp.Message)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/users", request.CreateUserReq{}, h.Create)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
	}, newUserHandlerDeps)
}

func TestUserHandler_Update(t *testing.T) {
	t.Parallel()
	newReq := func() request.UpdateUserReq {
		return request.UpdateUserReq{
			Email: "john.doe.updated@example.com",
		}
	}

	testutil.RunStepCases(t, []testutil.TestStepCase[*userHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("Update", mock.Anything, mock.MatchedBy(func(user *domain.User) bool {
					return user != nil && user.ID == 1 && user.Email == newReq().Email
				})).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/users/1", newReq(), h.Update,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("Update", mock.Anything, mock.MatchedBy(func(user *domain.User) bool {
					return user != nil && user.ID == 1
				})).
					Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/users/1", newReq(), h.Update,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				invalid := map[string]any{"email": "invalid-email"}
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/users/1", invalid, h.Update,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
		{
			Name: "error-binding-uri",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/users/abc", newReq(), h.Update,
					map[string]any{"id": "abc"},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
		{
			Name: "error-no-fields-to-update",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/users/1", request.UpdateUserReq{}, h.Update,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusBadRequest, d.httpCode)
				require.Equal(t, "No fields to update", d.resp.Message)
			},
		},
	}, newUserHandlerDeps)
}

func TestUserHandler_List(t *testing.T) {
	t.Parallel()

	testutil.RunStepCases(t, []testutil.TestStepCase[*userHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("List", mock.Anything, 2, 5, "", "", "").
					Return(&domain.PaginationResult{
						Data: []*domain.User{
							{ID: 1, Email: "john.doe@example.com"},
							{ID: 2, Email: "jane.smith@example.com"},
						},
						Meta: &domain.MetaData{CurrentPage: 2, PerPage: 5, TotalPages: 3, TotalCount: 12},
					}, nil).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users?page=2&limit=5", nil, h.List,
					nil, nil)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
				require.Equal(t, "success", d.resp.Message)

				data, ok := d.resp.Data.([]interface{})
				require.True(t, ok)
				require.Len(t, data, 2)

				first, ok := data[0].(map[string]interface{})
				require.True(t, ok)
				require.Equal(t, "john.doe@example.com", first["email"])

				require.NotNil(t, d.resp.Meta)
				require.Equal(t, int64(2), d.resp.Meta.CurrentPage)
				require.Equal(t, int64(5), d.resp.Meta.PerPage)
				require.Equal(t, int64(3), d.resp.Meta.TotalPages)
				require.Equal(t, int64(12), d.resp.Meta.TotalCount)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("List", mock.Anything, 2, 5, "", "", "").
					Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users?page=2&limit=5", nil, h.List,
					nil, nil)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
				require.Equal(t, "internal server error", d.resp.Message)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users?page=abc", nil, h.List)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
	}, newUserHandlerDeps)
}

func TestUserHandler_Delete(t *testing.T) {
	t.Parallel()

	testutil.RunStepCases(t, []testutil.TestStepCase[*userHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("Delete", mock.Anything, int64(1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/users/1", nil, h.Delete,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("Delete", mock.Anything, int64(1)).Return(domain.ErrNotFound).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/users/1", nil, h.Delete,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/users/abc", nil, h.Delete,
					map[string]any{"id": "abc"},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
	}, newUserHandlerDeps)
}

func TestUserHandler_FindAll(t *testing.T) {
	t.Parallel()
	testutil.RunStepCases(t, []testutil.TestStepCase[*userHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("FindAll", mock.Anything).Return([]domain.User{
					{ID: 1, Email: "test@example.com"},
					{ID: 2, Email: "test2@example.com"},
				}, nil).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users/all", nil, h.FindAll)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
				data, ok := d.resp.Data.([]interface{})
				require.True(t, ok)
				require.Len(t, data, 2)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("FindAll", mock.Anything).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users/all", nil, h.FindAll)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
				require.Equal(t, "internal server error", d.resp.Message)
			},
		},
	}, newUserHandlerDeps)
}

func TestUserHandler_GetByID(t *testing.T) {
	t.Parallel()

	testutil.RunStepCases(t, []testutil.TestStepCase[*userHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("GetByID", mock.Anything, int64(1)).
					Return(&domain.User{ID: 1, Email: "john.doe@example.com"}, nil).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users/1", nil, h.GetByID,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
				data, ok := d.resp.Data.(map[string]interface{})
				require.True(t, ok)
				require.Equal(t, "john.doe@example.com", data["email"])
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *userHandlerDeps) {
				d.userUC.On("GetByID", mock.Anything, int64(1)).
					Return(nil, domain.ErrNotFound).Once()
			},
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users/1", nil, h.GetByID,
					map[string]any{"id": int64(1)},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *userHandlerDeps) error {
				h := delivery.NewUserHandler(d.userUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/users/abc", nil, h.GetByID,
					map[string]any{"id": "abc"},
				)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *userHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
	}, newUserHandlerDeps)
}
