package gorm

import (
	"context"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/pkg/persistence"

	"gorm.io/gorm"
)

type userRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *userRepo {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	row := newUserRow(user)
	err := translate(r.db.WithContext(ctx).Create(row).Error)
	return row.entity(), err
}

func (r *userRepo) Update(ctx context.Context, user *domain.User) error {
	return changed(r.db.WithContext(ctx).Updates(newUserRow(user)))
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	user := &userRow{}
	err := translate(r.db.WithContext(ctx).First(user, id).Error)
	return user.entity(), err
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user userRow
	err := r.db.WithContext(ctx).First(&user, "email = ?", email).Error
	if err != nil {
		return nil, translate(err)
	}

	return user.entity(), nil
}

func (r *userRepo) List(ctx context.Context, pg *domain.Pagination) (*domain.PaginationResult, error) {
	var users []userRow
	query := r.db.WithContext(ctx).Model(&userRow{})

	// Validate sort field against allowed fields
	allowedSortFields := map[string]string{
		"id":         "id",
		"email":      "email",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}
	pg.ValidateSort(allowedSortFields)
	pg.SearchCols = []string{"email"}

	result, err := persistence.Paginate(query, pg, &users)
	if err != nil {
		return nil, err
	}
	items := make([]domain.User, len(users))
	for i := range users {
		items[i] = *users[i].entity()
	}
	result.Data = &items
	return result, nil
}

func (r *userRepo) FindAll(ctx context.Context) ([]domain.User, error) {
	var rows []userRow
	err := r.db.WithContext(ctx).Find(&rows).Error
	users := make([]domain.User, len(rows))
	for i := range rows {
		users[i] = *rows[i].entity()
	}
	return users, err
}

func (r *userRepo) Delete(ctx context.Context, id int64) error {
	return changed(r.db.WithContext(ctx).Delete(&userRow{}, id))
}

func (r *userRepo) HardDelete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&userRow{}, id).Error
}
