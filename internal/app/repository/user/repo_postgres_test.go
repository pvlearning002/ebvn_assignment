package repository_user

import (
	"errors"
	"regexp"
	"testing"
	"uuid"

	"github.com/DATA-DOG/go-sqlmock"
	googleuuid "github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newMockUserRepository(t *testing.T) (UserRepository, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	require.NoError(t, err)
	repo := NewUserRepositoryPostgres(db).(*UserRepositoryPostgresImpl)
	repo.db = db.Session(&gorm.Session{SkipHooks: true})
	return repo, mock
}

func TestNewUserRepositoryPostgres(t *testing.T) {
	repo, _ := newMockUserRepository(t)
	require.NotNil(t, repo)
	assert.IsType(t, &UserRepositoryPostgresImpl{}, repo)
}

func TestUserRepositoryPostgres_CreateUser(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	user := &model.User{ID: googleuuid.UUID(uuid.New()), Username: "alice", Email: "alice@example.com"}
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"order_no"}).AddRow(1))

	got, err := repo.CreateUser(user)
	require.NoError(t, err)
	require.Same(t, user, got)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_CreateUserError(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	user := &model.User{Username: "alice", Email: "alice@example.com"}
	wantErr := errors.New("insert failed")
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users"`)).WillReturnError(wantErr)

	got, err := repo.CreateUser(user)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByID(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.New()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "alice", "alice@example.com"))

	got, err := repo.GetUserByID(id)
	require.NoError(t, err)
	assert.Equal(t, googleuuid.UUID(id), got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByIDNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.New()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	got, err := repo.GetUserByID(id)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByUsername(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.New()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs("alice", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}).AddRow(id, "alice", "alice@example.com"))

	got, err := repo.GetUserByUsername("alice")
	require.NoError(t, err)
	assert.Equal(t, googleuuid.UUID(id), got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_GetUserByUsernameNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 ORDER BY "users"."id" LIMIT $2`)).
		WithArgs("missing", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email"}))

	got, err := repo.GetUserByUsername("missing")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_Login(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.New()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND password = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", "secret", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}).AddRow(id, "alice", "secret", "alice@example.com"))

	got, err := repo.Login("alice", "secret")
	require.NoError(t, err)
	assert.Equal(t, googleuuid.UUID(id), got.ID)
	assert.Equal(t, "alice", got.Username)
	assert.Equal(t, "secret", got.Password)
	assert.Equal(t, "alice@example.com", got.Email)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_LoginNotFound(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE username = $1 AND password = $2 ORDER BY "users"."id" LIMIT $3`)).
		WithArgs("alice", "wrong", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "username", "password", "email"}))

	got, err := repo.Login("alice", "wrong")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_UpdateUser(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	user := &model.User{ID: googleuuid.UUID(uuid.New()), Username: "alice", Email: "alice@example.com"}
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateUser(user))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepositoryPostgres_DeleteUser(t *testing.T) {
	repo, mock := newMockUserRepository(t)
	id := uuid.New()
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "users" WHERE id = $1`)).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteUser(id))
	require.NoError(t, mock.ExpectationsWereMet())
}
