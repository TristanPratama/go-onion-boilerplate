// Package postgres implements postgres connection.
package postgres

import (
	"context"
	"fmt"
	"go-onion-boilerplate/config"
	"log"
	"net/url"
	"strings"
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

func New(cfg config.Postgres, mode string, opts ...OptionDB) (*Postgres, error) {
	pgDB := &Postgres{
		maxPoolSize:  _defaultMaxPoolSize,
		connAttempts: _defaultConnAttempts,
		connTimeout:  _defaultConnTimeout,
	}

	for _, opt := range opts {
		opt(pgDB)
	}

	pgURL := &url.URL{
		Scheme:   "postgres",
		Host:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Path:     "/" + cfg.Name,
		RawQuery: url.Values{"sslmode": []string{cfg.SSLMode}}.Encode(),
	}

	if strings.TrimSpace(cfg.Password) != "" {
		pgURL.User = url.UserPassword(cfg.User, cfg.Password)
	} else {
		pgURL.User = url.User(cfg.User)
	}

	dsn := pgURL.String()

	level := logger.Warn
	if mode == "development" {
		level = logger.Info
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(level),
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

	var dbName, schema, searchPath string
	if err := pgDB.DB.WithContext(context.Background()).
		Raw("select current_database(), current_schema(), current_setting('search_path')").Row().Scan(&dbName, &schema, &searchPath); err == nil {
		log.Printf("PostgreSQL connected: database=%s schema=%s search_path=%s", dbName, schema, searchPath)
	}

	return pgDB, nil
}

// Close -.
func (p *Postgres) Close() {
	if p.DB != nil {
		sqlDB, err := p.DB.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	}
}
