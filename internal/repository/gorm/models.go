package gorm

import (
	"go-onion-boilerplate/internal/domain"
	"gorm.io/gorm"
	"time"
)

type userRow struct {
	ID        uint64         `gorm:"primaryKey;autoIncrement;column:id"`
	Email     string         `gorm:"column:email"`
	Password  string         `gorm:"column:password"`
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (userRow) TableName() string { return "users" }
func newUserRow(v *domain.User) *userRow {
	return &userRow{ID: v.ID, Email: v.Email, Password: v.Password, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
}
func (v *userRow) entity() *domain.User {
	return &domain.User{ID: v.ID, Email: v.Email, Password: v.Password, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
}

type todoRow struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement;column:id"`
	UserID      uint64         `gorm:"column:user_id;index"`
	Title       string         `gorm:"column:title"`
	Description string         `gorm:"column:description"`
	Completed   *bool          `gorm:"column:completed"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	UpdatedAt   time.Time      `gorm:"column:updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (todoRow) TableName() string { return "todos" }
func newTodoRow(v *domain.Todo) *todoRow {
	return &todoRow{ID: v.ID, UserID: v.UserID, Title: v.Title, Description: v.Description, Completed: v.Completed, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
}
func (v *todoRow) entity() *domain.Todo {
	return &domain.Todo{ID: v.ID, UserID: v.UserID, Title: v.Title, Description: v.Description, Completed: v.Completed, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
}
