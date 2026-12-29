package testutil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go-onion-boilerplate/pkg/utils"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var ginTestModeOnce sync.Once

func ensureGinTestMode() {
	ginTestModeOnce.Do(func() {
		gin.SetMode(gin.TestMode)
	})
}

// RunJSONHandler runs a Gin handler with a JSON body and returns HTTP status and decoded utils.Response.
// Optional params map (1st vararg) sets URL route parameters.
// Optional context map (2nd vararg) sets context values.
// It also ensures Gin runs in test mode (gin.TestMode) once per test process.
func RunJSONHandler(t *testing.T, method string, path string, payload any, fn func(*gin.Context), optParams ...map[string]any) (int, utils.Response) {
	t.Helper()
	ensureGinTestMode()

	b, err := json.Marshal(payload)
	require.NoError(t, err)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Set URL route parameters (1st optional map)
	if len(optParams) > 0 && optParams[0] != nil {
		c.Params = make(gin.Params, 0, len(optParams[0]))
		for key, value := range optParams[0] {
			c.Params = append(c.Params, gin.Param{Key: key, Value: fmt.Sprint(value)})
		}
	}

	// Set context values (2nd optional map)
	if len(optParams) > 1 && optParams[1] != nil {
		for key, value := range optParams[1] {
			c.Set(key, value)
		}
	}

	fn(c)

	var resp utils.Response
	if rec.Body.Len() > 0 {
		err = json.Unmarshal(rec.Body.Bytes(), &resp)
		require.NoError(t, err)
		require.Equal(t, rec.Code, resp.Status)
	} else {
		resp.Status = rec.Code
	}

	return rec.Code, resp
}

// SetupTestDB sets up a mock database for testing and returns the gorm DB instance, sqlmock, and a cleanup function.
func SetupTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn:       db,
		DriverName: "postgres",
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	cleanup := func() {
		_ = db.Close()
	}

	return gormDB, mock, cleanup
}

// TestStepCase is a flexible, modular test case structure.
// It supports separating Arrange/Mock (Setup), Act (Exec), and Assert (via Assert or WantErr/WantErrContains).
type TestStepCase[D any] struct {
	Name            string
	Setup           func(d D)
	Exec            func(ctx context.Context, d D) error
	Assert          func(t *testing.T, err error)
	AssertWithDeps  func(t *testing.T, d D, err error)
	WantErr         error
	WantErrContains string
}

// TestUsecaseStepCase is kept for backward compatibility.
// Prefer using TestStepCase directly.
type TestUsecaseStepCase[D any] = TestStepCase[D]

// TestRepoStepCase is an alias to reuse the same runner for repository tests.
type TestRepoStepCase[D any] = TestStepCase[D]

func assertStepCaseErr(t *testing.T, err error, wantErr error, wantErrContains string) {
	t.Helper()
	if wantErr == nil && wantErrContains == "" {
		require.NoError(t, err)
		return
	}

	require.Error(t, err)
	if wantErr != nil {
		require.ErrorIs(t, err, wantErr)
	}

	if wantErrContains != "" {
		require.Contains(t, err.Error(), wantErrContains)
	}
}

func runStepCase[D any](t *testing.T, c TestStepCase[D], deps D) {
	t.Helper()
	if c.Setup != nil {
		c.Setup(deps)
	}
	require.NotNil(t, c.Exec)

	err := c.Exec(context.Background(), deps)
	if c.AssertWithDeps != nil {
		c.AssertWithDeps(t, deps, err)
		return
	}

	if c.Assert != nil {
		c.Assert(t, err)
		return
	}

	assertStepCaseErr(t, err, c.WantErr, c.WantErrContains)
}

// RunStepCases runs modular table-driven tests.
func RunStepCases[D any](t *testing.T, cases []TestStepCase[D], newDeps func(t *testing.T) D) {
	t.Helper()
	require.NotNil(t, newDeps)

	for _, c := range cases {
		c := c
		t.Run(c.Name, func(t *testing.T) {
			t.Parallel()
			runStepCase(t, c, newDeps(t))
		})
	}
}

// RunUsecaseStepCases runs modular table-driven usecase tests.
// Kept for compatibility; delegates to RunStepCases.
func RunUsecaseStepCases[D any](t *testing.T, cases []TestUsecaseStepCase[D], newDeps func(t *testing.T) D) {
	RunStepCases(t, cases, newDeps)
}

// RunRepoStepCases runs modular table-driven repository tests.
// It is the same as RunStepCases, but provided for readability.
func RunRepoStepCases[D any](t *testing.T, cases []TestRepoStepCase[D], newDeps func(t *testing.T) D) {
	RunStepCases(t, cases, newDeps)
}
