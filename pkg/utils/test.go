package utils

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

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
		db.Close()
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

type TestHandlerCase[S any] struct {
	Name     string
	Mock     func(svc S)
	Res      interface{}
	Err      error
	HttpCode int
}
