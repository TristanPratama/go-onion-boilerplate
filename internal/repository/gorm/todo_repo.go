package gorm

import (
	"context"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/pkg/persistence"

	"gorm.io/gorm"
)

type todoRepo struct {
	db *gorm.DB
}

func NewTodoRepo(db *gorm.DB) *todoRepo {
	return &todoRepo{db: db}
}

func (r *todoRepo) Create(ctx context.Context, todo *domain.Todo) (*domain.Todo, error) {
	return todo, r.db.WithContext(ctx).Create(todo).Error
}

func (r *todoRepo) Update(ctx context.Context, todo *domain.Todo) error {
	return r.db.WithContext(ctx).Updates(todo).Error
}

func (r *todoRepo) FindByID(ctx context.Context, id int64) (*domain.Todo, error) {
	todo := &domain.Todo{}
	return todo, r.db.WithContext(ctx).First(todo, id).Error
}

func (r *todoRepo) ListByUserID(ctx context.Context, userID int64, pg *domain.Pagination) (*domain.PaginationResult, error) {
	var todos []domain.Todo
	query := r.db.WithContext(ctx).Model(&domain.Todo{}).Where("user_id = ?", userID)

	allowedSortFields := map[string]string{
		"title":       "title",
		"description": "description",
		"created_at":  "created_at",
		"updated_at":  "updated_at",
	}
	pg.ValidateSort(allowedSortFields)
	pg.SearchCols = []string{"title", "description"}

	return persistence.Paginate(query, pg, &todos)
}

func (r *todoRepo) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&domain.Todo{}, id).Error
}

func (r *todoRepo) HardDelete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&domain.Todo{}, id).Error
}
