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
	testUserID   uint64 = 1
	testEmail           = "test@example.com"
	testPassword        = "Password123"

	listKeyword = "test"
	listPage    = 2
	listLimit   = 10
)

var (
	qInsertUser      = `INSERT INTO "users" .*RETURNING "id"`
	qUpdateUser      = `UPDATE "users" SET .*"email"=\$1,"password"=\$2,"created_at"=\$3,"updated_at"=\$4.*"id" = \$5`
	qSelectUserByID  = `SELECT \* FROM "users" WHERE .*"users"\."id" = \$1.*deleted_at.*IS NULL.*LIMIT \$2`
	qSelectUserEmail = `SELECT \* FROM "users" WHERE email = \$1.*deleted_at.*IS NULL.*LIMIT \$2`
	qSelectAllUsers  = `SELECT \* FROM "users" WHERE .*deleted_at.*IS NULL`
	qSoftDeleteUser  = `UPDATE "users" SET "deleted_at"=\$1 WHERE "users"\."id" = \$2 AND "users"\."deleted_at" IS NULL`
	qHardDeleteUser  = `DELETE FROM "users" WHERE "users"\."id" = \$1`
	qCountListUsers  = `SELECT count\(\*\) FROM "users" WHERE LOWER\(email\) LIKE \$1.*deleted_at.*IS NULL`
	qListUsers       = `SELECT \* FROM "users" WHERE LOWER\(email\) LIKE \$1.*deleted_at.*IS NULL ORDER BY email ASC LIMIT \$2 OFFSET \$3`
)

type userDeps struct {
	Mock   sqlmock.Sqlmock
	Repo   domain.UserRepository
	Input  *domain.User
	Pg     *domain.Pagination
	Result *domain.PaginationResult
}

func newUserDeps(t *testing.T, input *domain.User, pg *domain.Pagination) *userDeps {
	t.Helper()
	db, mock, cleanup := testutil.SetupTestDB(t)
	t.Cleanup(cleanup)

	return &userDeps{
		Mock:  mock,
		Repo:  gorm.NewUserRepo(db),
		Input: input,
		Pg:    pg,
	}
}

func newInputUser(now time.Time) *domain.User {
	return &domain.User{
		ID:        testUserID,
		Email:     testEmail,
		Password:  testPassword,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestCreateUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success create",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectQuery(qInsertUser).
					WithArgs(d.Input.Email, d.Input.Password, d.Input.CreatedAt, d.Input.UpdatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail create",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectQuery(qInsertUser).
					WithArgs(d.Input.Email, d.Input.Password, d.Input.CreatedAt, d.Input.UpdatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectQuery(qInsertUser).
					WithArgs(d.Input.Email, d.Input.Password, d.Input.CreatedAt, d.Input.UpdatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.Create(ctx, d.Input)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		now := time.Now()
		return newUserDeps(t, newInputUser(now), nil)
	})
}

func TestUpdateUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success update",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qUpdateUser).
					WithArgs(d.Input.Email, d.Input.Password, d.Input.CreatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail update",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qUpdateUser).
					WithArgs(d.Input.Email, d.Input.Password, d.Input.CreatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qUpdateUser).
					WithArgs(d.Input.Email, d.Input.Password, d.Input.CreatedAt, sqlmock.AnyArg(), d.Input.ID).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Update(ctx, d.Input)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		now := time.Now()
		return newUserDeps(t, newInputUser(now), nil)
	})
}

func TestFindByIDUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success find",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qSelectUserByID).
					WithArgs(d.Input.ID, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password"}).
						AddRow(d.Input.ID, d.Input.Email, d.Input.Password))
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.FindByID(ctx, int64(d.Input.ID))
				return err
			},
		},
		{
			Name: "failed to find",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qSelectUserByID).
					WithArgs(d.Input.ID, 1).
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.FindByID(ctx, int64(d.Input.ID))
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		now := time.Now()
		return newUserDeps(t, newInputUser(now), nil)
	})
}

func TestDeleteUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success delete",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qSoftDeleteUser).
					WithArgs(sqlmock.AnyArg(), 1).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Delete(ctx, 1)
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Delete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail delete",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qSoftDeleteUser).
					WithArgs(sqlmock.AnyArg(), 1).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Delete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qSoftDeleteUser).
					WithArgs(sqlmock.AnyArg(), 1).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.Delete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		return newUserDeps(t, nil, nil)
	})
}

func TestHardDeleteUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success delete",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qHardDeleteUser).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.HardDelete(ctx, 1)
			},
		},
		{
			Name: "fail to begin transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin().WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.HardDelete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail delete",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qHardDeleteUser).
					WithArgs(1).
					WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.HardDelete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "fail to commit transaction",
			Setup: func(d *userDeps) {
				d.Mock.ExpectBegin()
				d.Mock.ExpectExec(qHardDeleteUser).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(1, 1))
				d.Mock.ExpectCommit().WillReturnError(constant.ErrExpectedError)
				d.Mock.ExpectRollback()
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				return d.Repo.HardDelete(ctx, 1)
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		return newUserDeps(t, nil, nil)
	})
}
func TestFindByEmailUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success find",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qSelectUserEmail).
					WithArgs(d.Input.Email, 1).
					WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password"}).
						AddRow(d.Input.ID, d.Input.Email, d.Input.Password))
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.FindByEmail(ctx, d.Input.Email)
				return err
			},
		},
		{
			Name: "failed to find",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qSelectUserEmail).
					WithArgs(d.Input.Email, 1).
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.FindByEmail(ctx, d.Input.Email)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		now := time.Now()
		return newUserDeps(t, newInputUser(now), nil)
	})
}

func TestFindAllUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success find all",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qSelectAllUsers).
					WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password"}).
						AddRow(testUserID, testEmail, testPassword))
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.FindAll(ctx)
				return err
			},
		},
		{
			Name: "failed to find all",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qSelectAllUsers).
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.FindAll(ctx)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		return newUserDeps(t, nil, nil)
	})
}

func TestListUser(t *testing.T) {
	t.Parallel()

	testutil.RunRepoStepCases(t, []testutil.TestRepoStepCase[*userDeps]{
		{
			Name: "success find all pagination",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qCountListUsers).
					WithArgs("%" + listKeyword + "%").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))

				d.Mock.ExpectQuery(qListUsers).
					WithArgs("%"+listKeyword+"%", listLimit, listLimit).
					WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password"}).
						AddRow(testUserID, testEmail, testPassword))
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				res, err := d.Repo.List(ctx, d.Pg)
				d.Result = res
				return err
			},
			AssertWithDeps: func(t *testing.T, d *userDeps, err error) {
				require.NoError(t, err)
				require.NotNil(t, d.Result)
				require.NotNil(t, d.Result.Meta)
				require.EqualValues(t, 2, d.Result.Meta.CurrentPage)
				require.EqualValues(t, 10, d.Result.Meta.PerPage)
				require.EqualValues(t, 2, d.Result.Meta.TotalPages)
				require.EqualValues(t, 11, d.Result.Meta.TotalCount)

				users, ok := d.Result.Data.(*[]domain.User)
				require.True(t, ok)
				require.Len(t, *users, 1)
				require.Equal(t, uint64(1), (*users)[0].ID)
				require.Equal(t, "test@example.com", (*users)[0].Email)
			},
		},
		{
			Name: "failed to count",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qCountListUsers).
					WithArgs("%" + listKeyword + "%").
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.List(ctx, d.Pg)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
		{
			Name: "failed to find all pagination",
			Setup: func(d *userDeps) {
				d.Mock.ExpectQuery(qCountListUsers).
					WithArgs("%" + listKeyword + "%").
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))

				d.Mock.ExpectQuery(qListUsers).
					WithArgs("%"+listKeyword+"%", listLimit, listLimit).
					WillReturnError(constant.ErrExpectedError)
			},
			Exec: func(ctx context.Context, d *userDeps) error {
				_, err := d.Repo.List(ctx, d.Pg)
				return err
			},
			WantErr: constant.ErrExpectedError,
		},
	}, func(t *testing.T) *userDeps {
		pg := domain.NewPagination(listPage, listLimit, listKeyword, "email", "ASC", nil)
		return newUserDeps(t, nil, pg)
	})
}
