package gorm_test

import (
	"context"
	"go-onion-boilerplate/internal/domain"
	"go-onion-boilerplate/internal/repository/gorm"
	"go-onion-boilerplate/internal/testutil"

	"go-onion-boilerplate/pkg/utils/constant"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

const (
	testTodoID      uint64 = 1
	testTodoUserID  uint64 = 99
	testTitle              = "Buy groceries"
	testDescription        = "Need to buy milk and eggs"

	listTodoKeyword = "buy"
	listTodoPage    = 2
	listTodoLimit   = 10
)

var (
	qInsertTodo       = `INSERT INTO "todos" .*RETURNING "id"`
	qUpdateTodo       = `UPDATE "todos" SET "title"=\$1.*"description"=\$2.*"completed"=\$3.*"updated_at"=\$4.*user_id = \$5.*"id" = \$6`
	qSelectTodoByID   = `SELECT \* FROM "todos" WHERE .*user_id = \$1.*"todos"\."id" = \$2.*deleted_at.*IS NULL.*LIMIT \$3`
	qSoftDeleteTodo   = `UPDATE "todos" SET "deleted_at"=\$1 WHERE .*user_id = \$2.*"todos"\."id" = \$3.*deleted_at.*IS NULL`
	qHardDeleteTodo   = `DELETE FROM "todos" WHERE .*user_id = \$1.*"todos"\."id" = \$2`
	qCountTodosByUser = `SELECT count\(\*\) FROM "todos" WHERE .*user_id = \$1.*LOWER\(title\) LIKE \$2.*LOWER\(description\) LIKE \$3.*deleted_at.*IS NULL`
	qListTodosByUser  = `SELECT \* FROM "todos" WHERE .*user_id = \$1.*LOWER\(title\) LIKE \$2.*LOWER\(description\) LIKE \$3.*deleted_at.*IS NULL ORDER BY title ASC LIMIT \$4 OFFSET \$5`
)

type todoDeps struct {
	Mock   sqlmock.Sqlmock
	Repo   domain.TodoRepository
	Input  *domain.Todo
	Pg     *domain.Pagination
	Result *domain.PaginationResult
}

func newTodoDeps(t *testing.T, input *domain.Todo, pg *domain.Pagination) *todoDeps {
	t.Helper()
	db, mock, cleanup := testutil.SetupTestDB(t)
	t.Cleanup(cleanup)

	return &todoDeps{
		Mock:  mock,
		Repo:  gorm.NewTodoRepo(db),
		Input: input,
		Pg:    pg,
	}
}

func newInputTodo(now time.Time) *domain.Todo {
	completed := false
	return &domain.Todo{
		ID:          testTodoID,
		UserID:      testTodoUserID,
		Title:       testTitle,
		Description: testDescription,
		Completed:   &completed,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func newInputTodoNoTime() *domain.Todo {
	completed := false
	return &domain.Todo{
		ID:          testTodoID,
		UserID:      testTodoUserID,
		Title:       testTitle,
		Description: testDescription,
		Completed:   &completed,
	}
}

func TestCreateTodo(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*todoDeps]{
		{
			Name: "success create",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectQuery(qInsertTodo).
					WithArgs(d.Input.UserID, d.Input.Title, d.Input.Description, *d.Input.Completed, d.Input.CreatedAt, d.Input.UpdatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail create",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectQuery(qInsertTodo).
					WithArgs(d.Input.UserID, d.Input.Title, d.Input.Description, *d.Input.Completed, d.Input.CreatedAt, d.Input.UpdatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectQuery(qInsertTodo).
					WithArgs(d.Input.UserID, d.Input.Title, d.Input.Description, *d.Input.Completed, d.Input.CreatedAt, d.Input.UpdatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *todoDeps {
		now := time.Now()
		return newTodoDeps(t, newInputTodo(now), nil)
	})
}

func TestUpdateTodo(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*todoDeps]{
		{
			Name: "success update",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qUpdateTodo).
					WithArgs(d.Input.Title, d.Input.Description, *d.Input.Completed, sqlmock.AnyArg(), d.Input.UserID, d.Input.ID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail update",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qUpdateTodo).
					WithArgs(d.Input.Title, d.Input.Description, *d.Input.Completed, sqlmock.AnyArg(), d.Input.UserID, d.Input.ID).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qUpdateTodo).
					WithArgs(d.Input.Title, d.Input.Description, *d.Input.Completed, sqlmock.AnyArg(), d.Input.UserID, d.Input.ID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *todoDeps {
		return newTodoDeps(t, newInputTodoNoTime(), nil)
	})
}

func TestFindByIDTodo(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*todoDeps]{
		{
			Name: "success find",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectQuery(qSelectTodoByID).
					WithArgs(testTodoUserID, d.Input.ID, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title", "description", "completed"}).
						AddRow(d.Input.ID, d.Input.UserID, d.Input.Title, d.Input.Description, *d.Input.Completed))
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.FindByID(ctx, int64(d.Input.ID), testTodoUserID)
				return err
			},
		},
		{
			Name: "failed to find",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectQuery(qSelectTodoByID).
					WithArgs(testTodoUserID, d.Input.ID, 1).
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.FindByID(ctx, int64(d.Input.ID), testTodoUserID)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *todoDeps {
		return newTodoDeps(t, newInputTodo(time.Now()), nil)
	})
}

func TestDeleteTodo(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*todoDeps]{
		{
			Name: "success delete",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qSoftDeleteTodo).
					WithArgs(sqlmock.AnyArg(), testTodoUserID, testTodoID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Delete(ctx, int64(testTodoID), testTodoUserID)
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Delete(ctx, int64(testTodoID), testTodoUserID)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail delete",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qSoftDeleteTodo).
					WithArgs(sqlmock.AnyArg(), testTodoUserID, testTodoID).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Delete(ctx, int64(testTodoID), testTodoUserID)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qSoftDeleteTodo).
					WithArgs(sqlmock.AnyArg(), testTodoUserID, testTodoID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.Delete(ctx, int64(testTodoID), testTodoUserID)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *todoDeps {
		return newTodoDeps(t, newInputTodo(time.Now()), nil)
	})
}

func TestHardDeleteTodo(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*todoDeps]{
		{
			Name: "success delete",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qHardDeleteTodo).
					WithArgs(testTodoUserID, testTodoID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.HardDelete(ctx, int64(testTodoID), testTodoUserID)
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.HardDelete(ctx, int64(testTodoID), testTodoUserID)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail delete",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qHardDeleteTodo).
					WithArgs(testTodoUserID, testTodoID).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.HardDelete(ctx, int64(testTodoID), testTodoUserID)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qHardDeleteTodo).
					WithArgs(testTodoUserID, testTodoID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				return d.Repo.HardDelete(ctx, int64(testTodoID), testTodoUserID)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *todoDeps {
		return newTodoDeps(t, newInputTodo(time.Now()), nil)
	})
}

func TestListByUserIDTodo(t *testing.T) {
	t.Parallel()

	userID := int64(testTodoUserID)
	keyword := listTodoKeyword

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*todoDeps]{
		{
			Name: "success list",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectQuery(qCountTodosByUser).
					WithArgs(userID, "%"+keyword+"%", "%"+keyword+"%").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))

				d.Mock.ExpectQuery(qListTodosByUser).
					WithArgs(userID, "%"+keyword+"%", "%"+keyword+"%", listTodoLimit, listTodoLimit).
					WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "title", "description", "completed"}).
						AddRow(testTodoID, testTodoUserID, testTitle, testDescription, false))
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				res, err := d.Repo.ListByUserID(ctx, userID, d.Pg)
				d.Result = res
				return err
			},
			AssertWithDeps: func(t *testing.T, d *todoDeps, err error) {
				require.NoError(t, err)
				require.NotNil(t, d.Result)
				require.NotNil(t, d.Result.Meta)
				require.EqualValues(t, listTodoPage, d.Result.Meta.CurrentPage)
				require.EqualValues(t, listTodoLimit, d.Result.Meta.PerPage)
				require.EqualValues(t, 2, d.Result.Meta.TotalPages)
				require.EqualValues(t, 11, d.Result.Meta.TotalCount)

				todos, ok := d.Result.Data.(*[]domain.Todo)
				require.True(t, ok)
				require.Len(t, *todos, 1)
				require.Equal(t, testTodoID, (*todos)[0].ID)
				require.Equal(t, testTodoUserID, (*todos)[0].UserID)
				require.Equal(t, testTitle, (*todos)[0].Title)
			},
		},
		{
			Name: "failed to count",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectQuery(qCountTodosByUser).
					WithArgs(userID, "%"+keyword+"%", "%"+keyword+"%").
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.ListByUserID(ctx, userID, d.Pg)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "failed to list",
			Setup: func(d *todoDeps) {
				d.Mock.ExpectQuery(qCountTodosByUser).
					WithArgs(userID, "%"+keyword+"%", "%"+keyword+"%").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))

				d.Mock.ExpectQuery(qListTodosByUser).
					WithArgs(userID, "%"+keyword+"%", "%"+keyword+"%", listTodoLimit, listTodoLimit).
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *todoDeps) error {
				_, err := d.Repo.ListByUserID(ctx, userID, d.Pg)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *todoDeps {
		pg := domain.NewPagination(listTodoPage, listTodoLimit, keyword, "title", "ASC", nil)
		return newTodoDeps(t, newInputTodo(time.Now()), pg)
	})
}
