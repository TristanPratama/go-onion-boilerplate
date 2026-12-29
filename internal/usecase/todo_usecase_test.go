package usecase_test

import (
	"context"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/mocks"
	"go-onion-boilerplate/internal/testutil"
	"go-onion-boilerplate/internal/usecase"

	"go-onion-boilerplate/pkg/utils/constant"
	"testing"

	"github.com/stretchr/testify/mock"
)

type todoDeps struct {
	todoRepo *mocks.TodoRepository
}

func newTodoDeps(t *testing.T) *todoDeps {
	t.Helper()
	return &todoDeps{
		todoRepo: mocks.NewTodoRepository(t),
	}
}

func TestTodoUsecase_Create(t *testing.T) {
	t.Parallel()
	newReq := func() *domain.Todo {
		return &domain.Todo{
			UserID:      1,
			Title:       "Sample Todo",
			Description: "This is a sample todo item.",
		}
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*todoDeps]{
		{
			Name: "success",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("Create", mock.Anything, mock.MatchedBy(func(t *domain.Todo) bool {
					return t != nil && t.UserID == newReq().UserID && t.Title == newReq().Title && t.Description == newReq().Description
				})).Return(&domain.Todo{ID: 1, UserID: newReq().UserID, Title: newReq().Title, Description: newReq().Description}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				_, err := uc.Create(ctx, newReq())
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("Create", mock.Anything, mock.Anything).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				_, err := uc.Create(ctx, newReq())
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newTodoDeps)
}

func TestTodoUsecase_Update(t *testing.T) {
	t.Parallel()
	newReq := func() *domain.Todo {
		return &domain.Todo{
			ID:          1,
			UserID:      1,
			Title:       "Updated Todo",
			Description: "This is an updated todo item.",
		}
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*todoDeps]{
		{
			Name: "success",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("Update", mock.Anything, mock.MatchedBy(func(t *domain.Todo) bool {
					return t != nil && t.ID == newReq().ID && t.UserID == newReq().UserID && t.Title == newReq().Title && t.Description == newReq().Description
				})).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				return uc.Update(ctx, newReq())
			},
		},
		{
			Name: "repo error",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("Update", mock.Anything, mock.Anything).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				return uc.Update(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newTodoDeps)
}

func TestTodoUsecase_GetByID(t *testing.T) {
	t.Parallel()

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*todoDeps]{
		{
			Name: "success",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("FindByID", mock.Anything, int64(1), uint64(1)).Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo", Description: "This is a sample todo item."}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				_, err := uc.GetByID(ctx, 1, 1)
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("FindByID", mock.Anything, int64(1), uint64(1)).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				_, err := uc.GetByID(ctx, 1, 1)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newTodoDeps)
}

func TestTodoUsecase_Delete(t *testing.T) {
	t.Parallel()

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*todoDeps]{
		{
			Name: "success",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("FindByID", mock.Anything, int64(1), uint64(1)).Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo", Description: "This is a sample todo item."}, nil).Once()
				d.todoRepo.On("Delete", mock.Anything, int64(1), uint64(1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				return uc.Delete(ctx, 1, 1)
			},
		},
		{
			Name: "todo not found",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("FindByID", mock.Anything, int64(1), uint64(1)).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				return uc.Delete(ctx, 1, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "delete error",
			Setup: func(d *todoDeps) {
				d.todoRepo.On("FindByID", mock.Anything, int64(1), uint64(1)).Return(&domain.Todo{ID: 1, UserID: 1, Title: "Sample Todo", Description: "This is a sample todo item."}, nil).Once()
				d.todoRepo.On("Delete", mock.Anything, int64(1), uint64(1)).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				return uc.Delete(ctx, 1, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newTodoDeps)
}

func TestTodoUsecase_FindByUserID(t *testing.T) {
	t.Parallel()
	request := func() (userID int64, page int, limit int, keyword string, sort string, order string) {
		return 1, 1, 10, "", "created_at", "desc"
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*todoDeps]{
		{
			Name: "success",
			Setup: func(d *todoDeps) {
				userID, page, limit, keyword, sort, order := request()
				d.todoRepo.On("ListByUserID", mock.Anything, userID, mock.MatchedBy(func(pg *domain.Pagination) bool {
					return pg != nil && pg.Page == page && pg.Limit == limit && pg.Keyword == keyword && pg.Sort == sort && pg.Order == order
				})).Return(&domain.PaginationResult{
					Data: []*domain.Todo{
						{ID: 1, UserID: uint64(userID), Title: "Sample Todo", Description: "This is a sample todo item."},
					},
					Meta: &domain.MetaData{CurrentPage: int64(page), PerPage: int64(limit), TotalPages: 1, TotalCount: 1},
				}, nil).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				userID, page, limit, keyword, sort, order := request()
				_, err := uc.FindByUserID(ctx, userID, page, limit, keyword, sort, order)
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *todoDeps) {
				userID, page, limit, keyword, sort, order := request()
				d.todoRepo.On("ListByUserID", mock.Anything, userID, mock.MatchedBy(func(pg *domain.Pagination) bool {
					return pg != nil && pg.Page == page && pg.Limit == limit && pg.Keyword == keyword && pg.Sort == sort && pg.Order == order
				})).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				uc := usecase.NewTodoUsecase(d.todoRepo)
				userID, page, limit, keyword, sort, order := request()
				_, err := uc.FindByUserID(ctx, userID, page, limit, keyword, sort, order)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newTodoDeps)
}
