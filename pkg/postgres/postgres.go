// Package postgres implements postgres connection.
package postgres

import (
	"fmt"
	"go-onion-boilerplate/config"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	_defaultMaxPoolSize  = 10
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
)

type Postgres struct {
	DB           *gorm.DB
	maxPoolSize  int
	connAttempts int
	connTimeout  time.Duration
}

func New(cfg config.Postgres, opts ...OptionDB) (*Postgres, error) {
	pgDB := &Postgres{
		maxPoolSize:  _defaultMaxPoolSize,
		connAttempts: _defaultConnAttempts,
		connTimeout:  _defaultConnTimeout,
	}

	for _, opt := range opts {
		opt(pgDB)
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("postgres - New - gorm.Open: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("postgres - New - db.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(pgDB.maxPoolSize)
	sqlDB.SetConnMaxIdleTime(pgDB.connTimeout)

	pgDB.DB = db

	for pgDB.connAttempts > 0 {
		err = pgDB.DB.Exec("SELECT 1").Error
		if err == nil {
			break
		}

		log.Printf("PostgreSQL is trying to connect, attempts left: %d", pgDB.connAttempts)
		time.Sleep(pgDB.connTimeout)
		pgDB.connAttempts--
	}

	if err != nil {
		return nil, fmt.Errorf("postgres - New - connAttempts == 0: %w", err)
	}

	return pgDB, nil
}

// Close -.
func (p *Postgres) Close() {
	if p.DB != nil {
		sqlDB, err := p.DB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}
