package repo_user

import (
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

	require.NoError(t, repo.CreateUser(user))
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
