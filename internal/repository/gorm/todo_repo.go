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
	row := newTodoRow(todo)
	err := translate(r.db.WithContext(ctx).Create(row).Error)
	return row.entity(), err
}

func (r *todoRepo) Update(ctx context.Context, todo *domain.Todo) error {
	return changed(r.db.WithContext(ctx).Where("user_id = ?", todo.UserID).Omit("UserID").Updates(newTodoRow(todo)))
}

func (r *todoRepo) FindByID(ctx context.Context, id int64, owner uint64) (*domain.Todo, error) {
	todo := &todoRow{}
	err := translate(r.db.WithContext(ctx).Where("user_id = ?", owner).First(todo, id).Error)
	return todo.entity(), err
}

func (r *todoRepo) ListByUserID(ctx context.Context, userID int64, pg *domain.Pagination) (*domain.PaginationResult, error) {
	var todos []todoRow
	query := r.db.WithContext(ctx).Model(&todoRow{}).Where("user_id = ?", userID)

	allowedSortFields := map[string]string{
		"title":       "title",
		"description": "description",
		"created_at":  "created_at",
		"updated_at":  "updated_at",
	}
	pg.ValidateSort(allowedSortFields)
	pg.SearchCols = []string{"title", "description"}

	result, err := persistence.Paginate(query, pg, &todos)
	if err != nil {
		return nil, err
	}
	items := make([]domain.Todo, len(todos))
	for i := range todos {
		items[i] = *todos[i].entity()
	}
	result.Data = &items
	return result, nil
}

func (r *todoRepo) Delete(ctx context.Context, id int64, owner uint64) error {
	return changed(r.db.WithContext(ctx).Where("user_id = ?", owner).Delete(&todoRow{}, id))
}

func (r *todoRepo) HardDelete(ctx context.Context, id int64, owner uint64) error {
	return changed(r.db.WithContext(ctx).Unscoped().Where("user_id = ?", owner).Delete(&todoRow{}, id))
}
