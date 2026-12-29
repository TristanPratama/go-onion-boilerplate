package usecase_test

import (
	"context"
	"encoding/json"
	"fmt"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/mocks"
	"go-onion-boilerplate/internal/testutil"
	"go-onion-boilerplate/internal/usecase"

	"go-onion-boilerplate/pkg/utils/constant"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

type userDeps struct {
	userRepo *mocks.UserRepository
	cache    *mocks.RedisCache
	crypto   *mocks.HashService
}

func newUserDeps(t *testing.T) *userDeps {
	t.Helper()
	return &userDeps{
		userRepo: mocks.NewUserRepository(t),
		cache:    mocks.NewRedisCache(t),
		crypto:   mocks.NewHashService(t),
	}
}

func TestUserUsecase_Create(t *testing.T) {
	t.Parallel()
	newReq := func() *domain.User {
		return &domain.User{
			Email:    "test@example.com",
			Password: "password123",
		}
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*userDeps]{
		{
			Name: "success",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashedPassword", nil).Once()
				d.userRepo.On("Create", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
					return u != nil && u.Email == newReq().Email && u.Password == "hashedPassword"
				})).Return(&domain.User{ID: 1, Email: newReq().Email, Password: "hashedPassword"}, nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.Create(ctx, newReq())
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashedPassword", nil).Once()
				d.userRepo.On("Create", mock.Anything, mock.Anything).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.Create(ctx, newReq())
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "Hash error",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("", constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.Create(ctx, newReq())
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "cache error",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashedPassword", nil).Once()
				d.userRepo.On("Create", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
					return u != nil && u.Email == newReq().Email && u.Password == "hashedPassword"
				})).Return(&domain.User{ID: 1, Email: newReq().Email, Password: "hashedPassword"}, nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.Create(ctx, newReq())
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newUserDeps)
}

func TestUserUsecase_Update(t *testing.T) {
	t.Parallel()
	newReq := func() *domain.User {
		return &domain.User{
			ID:       1,
			Email:    "test@example.com",
			Password: "password123",
		}
	}
	newReqNoPassword := func() *domain.User {
		return &domain.User{
			ID:    1,
			Email: "test@example.com",
		}
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*userDeps]{
		{
			Name: "success",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashedPassword", nil).Once()
				d.userRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
					return u != nil && u.ID == newReq().ID && u.Email == newReq().Email && u.Password == "hashedPassword"
				})).Return(nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Update(ctx, newReq())
			},
		},
		{
			Name: "success update without password",
			Setup: func(d *userDeps) {
				d.userRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
					return u != nil && u.ID == newReqNoPassword().ID && u.Email == newReqNoPassword().Email
				})).Return(nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Update(ctx, newReqNoPassword())
			},
		},
		{
			Name: "repo error",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashedPassword", nil).Once()
				d.userRepo.On("Update", mock.Anything, mock.Anything).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Update(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "cache error",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("hashedPassword", nil).Once()
				d.userRepo.On("Update", mock.Anything, mock.Anything).Return(nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Update(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "Hash error",
			Setup: func(d *userDeps) {
				d.crypto.On("CreatePasswordHash", mock.Anything, newReq().Password).Return("", constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Update(ctx, newReq())
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newUserDeps)
}

func TestUserUseCase_GetByID(t *testing.T) {
	t.Parallel()
	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*userDeps]{
		{
			Name: "success",
			Setup: func(d *userDeps) {
				d.cache.On("Get", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return("", constant.ErrExpectedError).Once()
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(&domain.User{ID: 1, Email: "test@example.com"}, nil).Once()
				d.cache.On("Set", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1), mock.AnythingOfType("string"), 10*time.Minute).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.GetByID(ctx, 1)
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *userDeps) {
				d.cache.On("Get", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return("", constant.ErrExpectedError).Once()
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.GetByID(ctx, 1)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "cache hit",
			Setup: func(d *userDeps) {
				user := &domain.User{ID: 1, Email: "test@example.com"}
				data, _ := json.Marshal(user)
				d.cache.On("Get", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(string(data), nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.GetByID(ctx, 1)
				return err
			},
			WantErr: nil,
		},
		{
			Name: "cache set error",
			Setup: func(d *userDeps) {
				d.cache.On("Get", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return("", constant.ErrExpectedError).Once()
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(&domain.User{ID: 1, Email: "test@example.com"}, nil).Once()
				d.cache.On("Set", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1), mock.AnythingOfType("string"), 10*time.Minute).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.GetByID(ctx, 1)
				return err
			},
			WantErr: nil,
		},
	}, newUserDeps)
}

func TestUserUseCase_FindAll(t *testing.T) {
	t.Parallel()
	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*userDeps]{
		{
			Name: "success",
			Setup: func(d *userDeps) {
				d.userRepo.On("FindAll", mock.Anything).Return([]domain.User{{ID: 1, Email: "test@example.com"}}, nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.FindAll(ctx)
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *userDeps) {
				d.userRepo.On("FindAll", mock.Anything).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				_, err := uc.FindAll(ctx)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newUserDeps)
}

func TestUserUseCase_List(t *testing.T) {
	t.Parallel()
	request := func() (page int, limit int, keyword string, sort string, order string) {
		return 1, 10, "", "created_at", "desc"
	}

	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*userDeps]{
		{
			Name: "success",
			Setup: func(d *userDeps) {
				page, limit, keyword, sort, order := request()
				d.userRepo.On("List", mock.Anything, mock.MatchedBy(func(pg *domain.Pagination) bool {
					return pg != nil && pg.Page == page && pg.Limit == limit && pg.Keyword == keyword && pg.Sort == sort && pg.Order == order
				})).Return(&domain.PaginationResult{
					Data: []domain.User{{ID: 1, Email: "test@example.com"}},
					Meta: &domain.MetaData{CurrentPage: int64(page), PerPage: int64(limit), TotalPages: 1, TotalCount: 1},
				}, nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				page, limit, keyword, sort, order := request()
				_, err := uc.List(ctx, page, limit, keyword, sort, order)
				return err
			},
		},
		{
			Name: "repo error",
			Setup: func(d *userDeps) {
				page, limit, keyword, sort, order := request()
				d.userRepo.On("List", mock.Anything, mock.MatchedBy(func(pg *domain.Pagination) bool {
					return pg != nil && pg.Page == page && pg.Limit == limit && pg.Keyword == keyword && pg.Sort == sort && pg.Order == order
				})).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				page, limit, keyword, sort, order := request()
				_, err := uc.List(ctx, page, limit, keyword, sort, order)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newUserDeps)
}

func TestUserUsecase_Delete(t *testing.T) {
	t.Parallel()
	testutil.RunUsecaseStepCases(t, []testutil.TestUsecaseStepCase[*userDeps]{
		{
			Name: "success",
			Setup: func(d *userDeps) {
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(&domain.User{ID: 1, Email: "test@example.com"}, nil).Once()
				d.userRepo.On("Delete", mock.Anything, int64(1)).Return(nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(nil).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Delete(ctx, 1)
			},
		},
		{
			Name: "user not found",
			Setup: func(d *userDeps) {
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(nil, constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Delete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "delete error",
			Setup: func(d *userDeps) {
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(&domain.User{ID: 1, Email: "test@example.com"}, nil).Once()
				d.userRepo.On("Delete", mock.Anything, int64(1)).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Delete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "cache error",
			Setup: func(d *userDeps) {
				d.userRepo.On("FindByID", mock.Anything, int64(1)).Return(&domain.User{ID: 1, Email: "test@example.com"}, nil).Once()
				d.userRepo.On("Delete", mock.Anything, int64(1)).Return(nil).Once()
				d.cache.On("Delete", mock.Anything, fmt.Sprintf(constant.CacheUserKey, 1)).Return(constant.ErrExpectedError).Once()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				uc := usecase.NewUserUsecase(d.userRepo, d.cache, d.crypto)
				return uc.Delete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, newUserDeps)
}
