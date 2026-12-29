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

	testutil.RunStepCases(t, []testutil.TestStepCase[*todoHandlerDeps]{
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
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", newReq(), h.Create, map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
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
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", newReq(), h.Create, map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
				require.Equal(t, "internal server error", d.resp.Message)
			},
		},
		{
			Name: "error-missing-user-id",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", newReq(), h.Create)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				invalid := map[string]any{"completed": "invalid-bool"}
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPost, "/api/v1/todos", invalid, h.Create,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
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

	testutil.RunStepCases(t, []testutil.TestStepCase[*todoHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).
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
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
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
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Existing Todo"}, nil).Once()
				d.todoUC.On("Update", mock.Anything, mock.MatchedBy(func(todo *domain.Todo) bool {
					return todo != nil && todo.ID == 1
				})).
					Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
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
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", invalid, h.Update,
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
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
					map[string]any{"id": int64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
		{
			Name: "error-mismatch-user-id",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(2)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Existing Todo"}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(2)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
		{
			Name: "error-binding-uri",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/abc", newReq(), h.Update,
					map[string]any{"id": "abc"},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
		{
			Name: "error-no-request-fields",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", nil, h.Update,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusBadRequest, d.httpCode)
			},
		},
		{
			Name: "error-todo-not-found",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).Return(nil, domain.ErrNotFound).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodPut, "/api/v1/todos/1", newReq(), h.Update,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
	}, newTodoHandlerDeps)
}

func TestTodoHandler_GetByID(t *testing.T) {
	t.Parallel()

	testutil.RunStepCases(t, []testutil.TestStepCase[*todoHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo"}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos/1", nil, h.GetByID,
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
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).Return(nil, domain.ErrNotFound).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos/1", nil, h.GetByID,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
		{
			Name: "error-missing-user-id",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos/1", nil, h.GetByID,
					map[string]any{"id": int64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos/abc", nil, h.GetByID,
					map[string]any{"id": "abc"},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
		{
			Name: "error-mismatch-user-id",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(2)).Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo"}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos/1", nil, h.GetByID,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(2)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
	}, newTodoHandlerDeps)
}

func TestTodoHandler_Delete(t *testing.T) {
	t.Parallel()

	testutil.RunStepCases(t, []testutil.TestStepCase[*todoHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo"}, nil).Once()
				d.todoUC.On("Delete", mock.Anything, int64(1), uint64(1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/todos/1", nil, h.Delete,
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
			Name: "error-record-not-found",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).Return(nil, domain.ErrNotFound).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/todos/1", nil, h.Delete,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(1)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo"}, nil).Once()
				d.todoUC.On("Delete", mock.Anything, int64(1), uint64(1)).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/todos/1", nil, h.Delete,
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
			Name: "error-missing-user-id",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/todos/1", nil, h.Delete,
					map[string]any{"id": int64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
		{
			Name: "error-mismatch-user-id",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("GetByID", mock.Anything, int64(1), uint64(2)).
					Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo"}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/todos/1", nil, h.Delete,
					map[string]any{"id": int64(1)},
					map[string]any{"user_id": uint64(2)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusNotFound, d.httpCode)
			},
		},
		{
			Name: "error-binding-uri",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodDelete, "/api/v1/todos/abc", nil, h.Delete,
					map[string]any{"id": "abc"},
					map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
	}, newTodoHandlerDeps)
}

func TestTodoHandler_List(t *testing.T) {
	t.Parallel()

	testutil.RunStepCases(t, []testutil.TestStepCase[*todoHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("FindByUserID", mock.Anything, int64(1), 2, 5, "milk", "created_at", "asc").
					Return(&domain.PaginationResult{
						Data: []*domain.Todo{
							{ID: 1, UserID: 1, Title: "Sample Todo", Description: "This is a sample todo item."},
							{ID: 2, UserID: 1, Title: "Second Todo", Description: "Another todo item."},
						},
						Meta: &domain.MetaData{CurrentPage: 2, PerPage: 5, TotalPages: 3, TotalCount: 12},
					}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos?page=2&limit=5&keyword=milk&sort=created_at&order=asc", nil, h.List,
					nil, map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
				require.Equal(t, "success", d.resp.Message)

				data, ok := d.resp.Data.([]interface{})
				require.True(t, ok)
				require.Len(t, data, 2)

				first, ok := data[0].(map[string]interface{})
				require.True(t, ok)
				require.Equal(t, "Sample Todo", first["title"])

				require.NotNil(t, d.resp.Meta)
				require.Equal(t, int64(2), d.resp.Meta.CurrentPage)
				require.Equal(t, int64(5), d.resp.Meta.PerPage)
				require.Equal(t, int64(3), d.resp.Meta.TotalPages)
				require.Equal(t, int64(12), d.resp.Meta.TotalCount)
			},
		},
		{
			Name: "error-usecase",
			Setup: func(d *todoHandlerDeps) {
				d.todoUC.On("FindByUserID", mock.Anything, int64(1), 2, 5, "milk", "created_at", "asc").
					Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos?page=2&limit=5&keyword=milk&sort=created_at&order=asc", nil, h.List,
					nil, map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusInternalServerError, d.httpCode)
				require.Equal(t, "internal server error", d.resp.Message)
			},
		},
		{
			Name: "error-missing-user-id",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos?page=2&limit=5&keyword=milk&sort=created_at&order=asc", nil, h.List)
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnauthorized, d.httpCode)
			},
		},
		{
			Name: "error-validation",
			Exec: func(ctx context.Context, d *todoHandlerDeps) error {
				h := delivery.NewTodoHandler(d.todoUC, d.binder, d.logger)
				d.httpCode, d.resp = testutil.RunJSONHandler(t, http.MethodGet, "/api/v1/todos?page=invalid&limit=5", nil, h.List,
					nil, map[string]any{"user_id": uint64(1)})
				return nil
			},
			AssertWithDeps: func(t *testing.T, d *todoHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusUnprocessableEntity, d.httpCode)
			},
		},
	}, newTodoHandlerDeps)
}
