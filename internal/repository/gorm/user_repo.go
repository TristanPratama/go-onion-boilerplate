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
	return user, translate(r.db.WithContext(ctx).Create(user).Error)
}

func (r *userRepo) Update(ctx context.Context, user *domain.User) error {
	return changed(r.db.WithContext(ctx).Updates(user))
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	user := &domain.User{}
	return user, translate(r.db.WithContext(ctx).First(user, id).Error)
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).First(&user, "email = ?", email).Error
	if err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

func (r *userRepo) List(ctx context.Context, pg *domain.Pagination) (*domain.PaginationResult, error) {
	var users []domain.User
	query := r.db.WithContext(ctx).Model(&domain.User{})

	// Validate sort field against allowed fields
	allowedSortFields := map[string]string{
		"id":         "id",
		"email":      "email",
		"created_at": "created_at",
		"updated_at": "updated_at",
	}
	pg.ValidateSort(allowedSortFields)
	pg.SearchCols = []string{"email"}

	return persistence.Paginate(query, pg, &users)
}

func (r *userRepo) FindAll(ctx context.Context) ([]domain.User, error) {
	users := []domain.User{}
	return users, r.db.WithContext(ctx).Find(&users).Error
}

func (r *userRepo) Delete(ctx context.Context, id int64) error {
	return changed(r.db.WithContext(ctx).Delete(&domain.User{}, id))
}

func (r *userRepo) HardDelete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&domain.User{}, id).Error
}
