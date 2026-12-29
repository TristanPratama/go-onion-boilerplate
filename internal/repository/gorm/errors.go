package gorm

import (
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"go-onion-boilerplate/internal/domain"
	"gorm.io/gorm"
)

func translate(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return domain.ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey), errors.As(err, &pg) && pg.Code == "23505":
		return domain.ErrConflict
	}
	return err
}
func changed(tx *gorm.DB) error {
	if tx.Error != nil {
		return translate(tx.Error)
	}
	if tx.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}
