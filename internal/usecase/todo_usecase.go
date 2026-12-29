package usecase

import (
	"context"
	"go-onion-boilerplate/internal/domain"
)

type todoUsecase struct {
	todoRepo domain.TodoRepository
}

func NewTodoUsecase(todoRepo domain.TodoRepository) *todoUsecase {
	return &todoUsecase{
		todoRepo: todoRepo,
	}
}

func (uc *todoUsecase) Create(ctx context.Context, todo *domain.Todo) (*domain.Todo, error) {
	return uc.todoRepo.Create(ctx, todo)
}

func (uc *todoUsecase) Update(ctx context.Context, todo *domain.Todo) error {
	return uc.todoRepo.Update(ctx, todo)
}

func (uc *todoUsecase) GetByID(ctx context.Context, id int64, owner uint64) (*domain.Todo, error) {
	return uc.todoRepo.FindByID(ctx, id, owner)
}

func (uc *todoUsecase) FindByUserID(ctx context.Context, id int64, page int, limit int, keyword, sort, order string) (*domain.PaginationResult, error) {
	pagination := domain.NewPagination(page, limit, keyword, sort, order, nil)

	result, err := uc.todoRepo.ListByUserID(ctx, id, pagination)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (uc *todoUsecase) Delete(ctx context.Context, id int64, owner uint64) error {
	_, err := uc.todoRepo.FindByID(ctx, id, owner)
	if err != nil {
		return err
	}

	return uc.todoRepo.Delete(ctx, id, owner)
}
