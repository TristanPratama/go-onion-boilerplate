package domain

import (
	"context"
	"time"
)

// User represents a user entity
type User struct {
	ID        uint64     `json:"id" example:"1"`
	Email     string     `json:"email" example:"user@example.com"`
	Password  string     `json:"-"`
	CreatedAt time.Time  `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time  `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt *time.Time `json:"deleted_at" swaggertype:"string" example:"2024-01-01T00:00:00Z"`
	Todos     []Todo     `json:"todos,omitempty"`
}

// UserRepository ...
type UserRepository interface {
	Create(ctx context.Context, user *User) (*User, error)
	Update(ctx context.Context, user *User) error
	FindAll(ctx context.Context) ([]User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Delete(ctx context.Context, id int64) error
	HardDelete(ctx context.Context, id int64) error
	List(ctx context.Context, pg *Pagination) (*PaginationResult, error)
}

// UserUsecase ...
type UserUsecase interface {
	Create(ctx context.Context, user *User) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*User, error)
	FindAll(ctx context.Context) ([]User, error)
	List(ctx context.Context, page int, limit int, keyword, sort, order string) (*PaginationResult, error)
}
