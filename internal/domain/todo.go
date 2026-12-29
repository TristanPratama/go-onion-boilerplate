package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// To-do item entity (domain model)
type Todo struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement;column:id" json:"id" example:"1"`
	UserID      uint64         `gorm:"column:user_id;index" json:"user_id" example:"1"`
	Title       string         `gorm:"column:title" json:"title" example:"Buy groceries"`
	Description string         `gorm:"column:description" json:"description" example:"Need to buy milk and eggs"`
	Completed   *bool          `gorm:"column:completed" json:"completed" example:"false"`
	CreatedAt   time.Time      `gorm:"column:created_at" json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time      `gorm:"column:updated_at" json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index" json:"deleted_at,omitempty" swaggertype:"string" example:"2024-01-01T00:00:00Z"`
	User        *User          `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

// Repository contract for to-do items
type TodoRepository interface {
	Create(ctx context.Context, Todo *Todo) (*Todo, error)
	Update(ctx context.Context, Todo *Todo) error
	FindByID(ctx context.Context, id int64, owner uint64) (*Todo, error)
	ListByUserID(ctx context.Context, userID int64, pg *Pagination) (*PaginationResult, error)
	Delete(ctx context.Context, id int64, owner uint64) error
	HardDelete(ctx context.Context, id int64, owner uint64) error
}

// Use case contract for to-do items
type TodoUsecase interface {
	Create(ctx context.Context, todo *Todo) (*Todo, error)
	Update(ctx context.Context, todo *Todo) error
	Delete(ctx context.Context, id int64, owner uint64) error
	GetByID(ctx context.Context, id int64, owner uint64) (*Todo, error)
	FindByUserID(ctx context.Context, id int64, page int, limit int, keyword, sort, order string) (*PaginationResult, error)
}
