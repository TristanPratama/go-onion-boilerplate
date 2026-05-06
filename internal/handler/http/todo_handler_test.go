package http_test

import (
	"context"
	"go-onion-boilerplate/internal/domain"
	delivery "go-onion-boilerplate/internal/handler/http"
	"go-onion-boilerplate/internal/mocks"
	"go-onion-boilerplate/internal/transport/request"
	"go-onion-boilerplate/pkg/utils"
	"go-onion-boilerplate/pkg/utils/constant"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type todoHandlerDeps struct {
	todoUC   *mocks.TodoUsecase
	binder   *utils.Binder
	logger   *mocks.Interface
	httpCode int
	resp     utils.Response
}

func newTodoHandlerDeps(t *testing.T) *todoHandlerDeps {
	t.Helper()
	return &todoHandlerDeps{
		todoUC: mocks.NewTodoUsecase(t),
		binder: utils.NewBinder(utils.NewValidator()),
		logger: mocks.NewInterface(t),
	}
}

func TestTodoHandler_Create(t *testing.T) {
	t.Parallel()
	newReq := func() request.CreateTodoReq {
		return request.CreateTodoReq{
			Title:       "Sample Todo",
			Description: "This is a sample todo item.",
		}
	}

	utils.RunStepCases(t, []utils.TestStepCase[*todoHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("Create", mock.Anything, mock.MatchedBy(func(todo *domain.Todo) bool {
					return todo != nil &&
						todo.UserID == 1 &&
						todo.Title == newReq().Title &&
						todo.Description == newReq().Description &&
						todo.Completed != nil &&
						!*todo.Completed
				})).Return(&domain.Todo{ID: 1, UserID: 1, Title: newReq().Title, Description: newReq().Description}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", newReq(), h.Create, map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, d.httpCode)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("Create", mock.Anything, mock.MatchedBy(func(todo *domain.Todo) bool {
					return todo != nil && todo.UserID == 1
				})).
					Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", newReq(), h.Create, map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
				require.Equal(t, "Failed to create todo", d.resp.Message)
			},
		},
		{
			Name: "error-missing-user-id",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", newReq(), h.Create)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
	}, newTodoHandlerDeps)
}

func TestTodoHandler_Update(t *testing.T) {
	t.Parallel()
	newReq := func() request.UpdateTodoReq {
		isCompleted := true
		return request.UpdateTodoReq{
			Title:       "Updated Todo",
			Description: "This is an updated todo item.",
			Completed:   &isCompleted,
		}
	}

	utils.RunStepCases(t, []utils.TestStepCase[*todoHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Existing Todo"}, nil).Once()
				d.todoUC.On("Update", mock.Anything, mock.MatchedBy(func(todo *domain.Todo) bool {
					return todo != nil &&
						todo.ID == 1 &&
						todo.Title == newReq().Title &&
						todo.Description == newReq().Description &&
						todo.Completed != nil &&
						*todo.Completed
				})).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Existing Todo"}, nil).Once()
				d.todoUC.On("Update", mock.Anything, mock.MatchedBy(func(todo *domain.Todo) bool {
					return todo != nil && todo.ID == 1
				})).
					Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				invalid := map[string]any{"completed": "invalid-bool"}
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", invalid, h.Update,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
		{
			Name: "error-missing-user-id",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = utils.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
					map[string]any{"id": int64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
	}, newTodoHandlerDeps)
}
