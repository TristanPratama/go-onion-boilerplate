package gorm_test

import (
	"crypto/rand"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go-onion-boilerplate/internal/domain"
	h "go-onion-boilerplate/internal/handler/http"
	repo "go-onion-boilerplate/internal/repository/gorm"
	"go-onion-boilerplate/internal/usecase"
	"go-onion-boilerplate/pkg/crypto"
	"go-onion-boilerplate/pkg/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestPostgresInvariants(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to test PostgreSQL")
	}
	cfg, err := url.Parse(dsn)
	require.NoError(t, err)
	root, err := gorm.Open(postgres.Open(dsn))
	require.NoError(t, err)
	pool, err := root.DB()
	require.NoError(t, err)
	defer func() { _ = pool.Close() }()
	schema := "test_" + strings.ToLower(rand.Text())
	require.NoError(t, root.Exec("CREATE SCHEMA "+schema).Error)
	defer func() { require.NoError(t, root.Exec("DROP SCHEMA "+schema+" CASCADE").Error) }()
	q := cfg.Query()
	q.Set("search_path", schema)
	cfg.RawQuery = q.Encode()
	db, err := gorm.Open(postgres.Open(cfg.String()))
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	defer func() { _ = sqlDB.Close() }()
	migrate := func(file string) {
		data, e := os.ReadFile("../../database/migration/" + file + ".sql")
		require.NoError(t, e)
		require.NoError(t, db.Exec(string(data)).Error)
	}
	migrate("000001_create_users_table.up")
	migrate("000002_create_todos_table.up")
	migrate("000003_harden.up")
	users := repo.NewUserRepo(db)
	todos := repo.NewTodoRepo(db)
	auth := usecase.NewAuthUsecase(users, crypto.NewHashService(), nil)
	router := gin.New()
	router.POST("/", h.NewAuthHandler(auth, utils.NewBinder(utils.NewValidator()), nil).SignUp)
	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Go(func() {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"email":"abc@example.org","password":"Aa123456<tag>"}`)))
			codes[i] = w.Code
		})
	}
	wg.Wait()
	require.ElementsMatch(t, []int{201, 409}, codes)
	ctx := t.Context()
	u, e := users.FindByEmail(ctx, "abc@example.org")
	require.NoError(t, e)
	require.True(t, crypto.NewHashService().ValidatePassword(ctx, u.Password, "Aa123456<tag>"))
	_, e = users.Create(ctx, &domain.User{Email: u.Email, Password: u.Password})
	require.ErrorIs(t, e, domain.ErrConflict)
	yes, no := true, false
	todo, e := todos.Create(ctx, &domain.Todo{UserID: u.ID, Title: "test", Description: "desc", Completed: &yes})
	require.NoError(t, e)
	id := int64(todo.ID)
	_, e = todos.FindByID(ctx, id, u.ID+1)
	require.ErrorIs(t, e, domain.ErrNotFound)
	require.ErrorIs(t, todos.Update(ctx, &domain.Todo{ID: todo.ID, UserID: u.ID + 1, Title: "changed"}), domain.ErrNotFound)
	require.ErrorIs(t, todos.Delete(ctx, id, u.ID+1), domain.ErrNotFound)
	require.NoError(t, todos.Update(ctx, &domain.Todo{ID: todo.ID, UserID: u.ID, Completed: &no}))
	item, e := todos.FindByID(ctx, id, u.ID)
	require.NoError(t, e)
	require.False(t, *item.Completed)
	require.Equal(t, "test", item.Title)
	require.NoError(t, users.Delete(ctx, int64(u.ID)))
	_, e = users.Create(ctx, &domain.User{Email: u.Email, Password: u.Password})
	require.NoError(t, e)
	migrate("000003_harden.down")
	migrate("000003_harden.up")
}
