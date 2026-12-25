package repository_user

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type repositoryStringUtilsMock struct {
	hash    func(string) (string, error)
	compare func(string, string) (bool, error)
}

type repositoryPostgresClientMock struct {
	db     *gorm.DB
	dbErr  error
	config *config.ConfigPostgres
}

func (m repositoryPostgresClientMock) GetDB() (*gorm.DB, error)            { return m.db, m.dbErr }
func (repositoryPostgresClientMock) GetDNS() string                        { return "" }
func (m repositoryPostgresClientMock) GetConfigDB() *config.ConfigPostgres { return m.config }
func (repositoryPostgresClientMock) OpenDB() error                         { return nil }
func (repositoryPostgresClientMock) CloseDB() error                        { return nil }
func (repositoryPostgresClientMock) PingDB() error                         { return nil }
func (repositoryPostgresClientMock) MigrateDBPostgres(string, utils.MigrationCategory, int) error {
	return nil
}

func (m repositoryStringUtilsMock) GenerateRandomString(int) (string, error) { return "", nil }
func (m repositoryStringUtilsMock) HashString(value string) (string, error) {
	if m.hash != nil {
		return m.hash(value)
	}
	return "hashed:" + value, nil
}
func (m repositoryStringUtilsMock) IsEqualsHash(value, hashed string) (bool, error) {
	if m.compare != nil {
		return m.compare(value, hashed)
	}
	return false, nil
}

func expectUserUniquenessChecks(mock sqlmock.Sqlmock, username, email string) {
	for _, check := range []struct{ field, value string }{{"username", username}, {"email", email}} {
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "users" WHERE ` + check.field + ` = $1`)).
			WithArgs(check.value).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	}
}

func newMockUserRepository(t *testing.T) (UserRepository, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	require.NoError(t, err)
	configErr, err := config.NewConfigError()
	require.NoError(t, err)
	logger := utils.NewLoggerUtils()
	repo := NewUserRepositoryPostgres(repositoryPostgresClientMock{
		db: db,
		config: &config.ConfigPostgres{
			AdminUsername: "admin", AdminPassword: "admin-secret", AdminEmail: "admin@example.com",
			AdminFirstname: "Admin", AdminMiddlename: "A", AdminLastname: "User",
		},
	}, &logger, repositoryStringUtilsMock{}, configErr).(*UserRepositoryPostgresImpl)
	return repo, mock
}

func TestNewUserRepositoryPostgres(t *testing.T) {
	repo, _ := newMockUserRepository(t)
	require.NotNil(t, repo)
	assert.IsType(t, &UserRepositoryPostgresImpl{}, repo)
}

func TestUserRepositoryPostgres_CreateUser(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	user := &model.User{BaseDBColumns: model.BaseDBColumns{ID: uuid.Must(uuid.NewV7())}, Username: "alice", Password: "secret", Email: "alice@example.com"}
	expectUserUniquenessChecks(mock, user.Username, user.Email)
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"order_no"}).AddRow(1))

	got, err := repo.CreateUser(user)
	require.NoError(t, err)
	require.Same(t, user, got)
	assert.Equal(t, "hashed:secret", got.Password)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_CreateUserHashError(t *testing.T) {
	wantErr := errors.New("hash failed")
	repo, mock := newMockUserRepository(t)
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{hash: func(string) (string, error) {
		return "", wantErr
	}}
	got, err := repo.CreateUser(&model.User{Password: "secret"})
	assert.Nil(t, got)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_CreateUserDatabaseError(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	wantErr := errors.New("insert failed")
	expectUserUniquenessChecks(mock, "alice", "alice@example.com")
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).WillReturnError(wantErr)

	got, err := repo.CreateUser(&model.User{Username: "alice", Email: "alice@example.com"})
	assert.Nil(t, got)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByID(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs(id, false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "alice", "alice@example.com"))

	got, err := repo.GetUserByID(id)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByIDNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs(id, false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	got, err := repo.GetUserByID(id)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByOrderNo(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE order_no = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs(42, false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no", "username", "email"}).AddRow(id, 42, "alice", "alice@example.com"))

	got, err := repo.GetUserByOrderNo(42)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, 42, got.OrderNo)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByOrderNoNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE order_no = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs(999, false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no", "username", "email"}))

	got, err := repo.GetUserByOrderNo(999)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByUsername(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "alice", "alice@example.com"))

	got, err := repo.GetUserByUsername("alice")
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByUsernameNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("missing", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	got, err := repo.GetUserByUsername("missing")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_Login(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{compare: func(value, hashed string) (bool, error) {
		return value == "secret" && hashed == "hashed:secret", nil
	}}
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}).AddRow(id, "alice", "hashed:secret", "alice@example.com"))

	got, err := repo.Login("alice", "secret")
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "hashed:secret", got.Password)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_LoginNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}))

	got, err := repo.Login("alice", "wrong")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_UpdateUser(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	user := &model.User{BaseDBColumns: model.BaseDBColumns{ID: uuid.Must(uuid.NewV7())}, Username: "alice", Password: "secret", Email: "alice@example.com"}
	expectUserUniquenessChecks(mock, user.Username, user.Email)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateUser(user))
	assert.Equal(t, "secret", user.Password)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_UpdateUserDoesNotHashPassword(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{hash: func(string) (string, error) {
		return "", errors.New("hash should not be called")
	}}
	user := &model.User{BaseDBColumns: model.BaseDBColumns{ID: uuid.Must(uuid.NewV7())}, Username: "alice", Password: "secret", Email: "alice@example.com"}
	expectUserUniquenessChecks(mock, user.Username, user.Email)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateUser(user))
	assert.Equal(t, "secret", user.Password)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_ChangePasswordHashError(t *testing.T) {
	wantErr := errors.New("hash failed")
	repo, mock := newMockUserRepository(t)
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{hash: func(string) (string, error) {
		return "", wantErr
	}}
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}).AddRow(id, "alice", "old-hash", "alice@example.com"))

	err := repo.ChangePassword(id, "new-password")
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_ChangePassword(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}).AddRow(id, "alice", "old-hash", "alice@example.com"))
	expectUserUniquenessChecks(mock, "alice", "alice@example.com")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.ChangePassword(id, "new-password", 42))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_ChangePasswordNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}))

	err := repo.ChangePassword(id, "new-password")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_UpdateUserDatabaseError(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	wantErr := errors.New("update failed")
	user := &model.User{BaseDBColumns: model.BaseDBColumns{ID: uuid.Must(uuid.NewV7())}, Username: "alice", Email: "alice@example.com"}
	expectUserUniquenessChecks(mock, user.Username, user.Email)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnError(wantErr)

	err := repo.UpdateUser(user)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_LoginQueryError(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	wantErr := errors.New("query failed")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", false, 1).WillReturnError(wantErr)

	got, err := repo.Login("alice", "secret")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_LoginCompareError(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	wantErr := errors.New("compare failed")
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{compare: func(string, string) (bool, error) {
		return false, wantErr
	}}
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}).AddRow(id, "alice", "hashed:secret", "alice@example.com"))

	got, err := repo.Login("alice", "secret")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_LoginPasswordMismatch(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{compare: func(string, string) (bool, error) {
		return false, nil
	}}
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}).AddRow(id, "alice", "hashed:secret", "alice@example.com"))

	got, err := repo.Login("alice", "wrong")
	assert.Nil(t, got)
	require.EqualError(t, err, "Wrong password")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_DeleteUserHard(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "alice", "alice@example.com"))
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "users" WHERE "users"."id" = $1`)).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteUserHard(id))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_DeleteUserHardNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	wantErr := gorm.ErrRecordNotFound
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	err := repo.DeleteUserHard(id)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_DeleteUser(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "is_deleted"}).AddRow(id, "alice", "alice@example.com", false))
	expectUserUniquenessChecks(mock, "alice", "alice@example.com")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteUser(id, 42))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_DeleteUserNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	err := repo.DeleteUser(id)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_InitAdminUserGetDBError(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	wantErr := errors.New("database unavailable")
	repo.(*UserRepositoryPostgresImpl).postgresDB = repositoryPostgresClientMock{dbErr: wantErr}

	got, err := repo.InitAdminUser()
	require.Nil(t, got)
	require.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_InitAdminUserAlreadyExists(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("admin", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "admin", "admin@example.com"))
	expectUserUniquenessChecks(mock, "admin", "admin@example.com")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	got, err := repo.InitAdminUser()
	require.NoError(t, err)
	require.Equal(t, id, got.ID)
	require.Equal(t, "admin", got.Username)
	require.Equal(t, "hashed:admin-secret", got.Password)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_InitAdminUserAlreadyExistsHashError(t *testing.T) {
	wantErr := errors.New("hash failed")
	repo, mock := newMockUserRepository(t)
	repo.(*UserRepositoryPostgresImpl).stringUtils = repositoryStringUtilsMock{hash: func(string) (string, error) {
		return "", wantErr
	}}
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("admin", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "admin", "admin@example.com"))

	got, err := repo.InitAdminUser()
	require.Nil(t, got)
	require.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_InitAdminUserAlreadyExistsUpdateError(t *testing.T) {
	wantErr := errors.New("update failed")
	repo, mock := newMockUserRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("admin", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "admin", "admin@example.com"))
	expectUserUniquenessChecks(mock, "admin", "admin@example.com")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnError(wantErr)

	got, err := repo.InitAdminUser()
	require.Nil(t, got)
	require.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_InitAdminUserCreatesMissingAdmin(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND is_deleted = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("admin", false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))
	expectUserUniquenessChecks(mock, "admin", "admin@example.com")
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"order_no"}).AddRow(1))

	got, err := repo.InitAdminUser()
	require.NoError(t, err)
	require.Equal(t, "admin", got.Username)
	require.Equal(t, "hashed:admin-secret", got.Password)
	require.Equal(t, "admin@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}
