package routes

import (
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go-onion-boilerplate/config"
	"go-onion-boilerplate/internal/container"
	"go-onion-boilerplate/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	sqlDB, _, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}))
	require.NoError(t, err)
	cfg := &config.Config{App: config.App{Mode: "production"}, HTTP: config.HTTP{BodyLimit: 1024}}
	infra := &container.InfraContainer{Config: cfg, DB: db, Logger: logger.New("error")}
	deps := &container.Container{Infra: infra, Services: &container.ServiceContainer{}, HTTP: &container.HTTPContainer{}}
	router := SetupRoutes(deps)
	check := func(path string, code int) {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		require.Equal(t, code, w.Code, path)
	}
	check("/healthz", 200)
	check("/readyz", 200)
	check("/swagger/index.html", 404)
	check("/api/v1/user", 404)
	cfg.Redis.Enabled = true
	check("/readyz", 503)
	server := miniredis.RunT(t)
	infra.Redis = redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	defer func() { _ = infra.Redis.Close() }()
	check("/readyz", 200)
	server.Close()
	check("/readyz", 503)
	cfg.Redis.Enabled = false
	_ = sqlDB.Close()
	check("/readyz", 503)
	check("/healthz", 200)
	cfg.Mode = "development"
	router = SetupRoutes(deps)
	check("/swagger/index.html", 200)
}
