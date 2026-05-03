package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// User represents a user entity
type User struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;column:id" json:"id" example:"1"`
	Email     string         `gorm:"column:email" json:"email" example:"user@example.com"`
	Password  string         `gorm:"column:password" json:"-"`
	CreatedAt time.Time      `gorm:"column:created_at" json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time      `gorm:"column:updated_at" json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"deleted_at,omitempty" swaggertype:"string" example:"2024-01-01T00:00:00Z"`
	Todos     []Todo         `gorm:"foreignKey:UserID;references:ID" json:"todos,omitempty"`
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
