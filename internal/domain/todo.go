package domain

import (
	"context"
	"time"
)

// To-do item entity (domain model)
type Todo struct {
	ID          uint64     `json:"id" example:"1"`
	UserID      uint64     `json:"user_id" example:"1"`
	Title       string     `json:"title" example:"Buy groceries"`
	Description string     `json:"description" example:"Need to buy milk and eggs"`
	Completed   *bool      `json:"completed" example:"false"`
	CreatedAt   time.Time  `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time  `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	DeletedAt   *time.Time `json:"deleted_at" swaggertype:"string" example:"2024-01-01T00:00:00Z"`
	User        *User      `json:"user,omitempty"`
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
