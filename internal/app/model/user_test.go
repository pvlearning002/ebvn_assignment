package model

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newUserModelDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)
	return db, mock
}

func expectUniqueCount(mock sqlmock.Sqlmock, field, value string, count int64) {
	query := `SELECT count(*) FROM "users" WHERE ` + field + ` = $1`
	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(value).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(count))
}

func TestUser_GetExecUserId(t *testing.T) {
	user := &User{}
	assert.Equal(t, 1, user.GetExecUserId())
	assert.Equal(t, 42, user.GetExecUserId(42))
}

func TestUser_SetTraceInfoInserted(t *testing.T) {
	user := &User{}
	require.NoError(t, user.SetTraceInfoInserted(42))
	require.False(t, user.IsDeleted)
	require.Equal(t, int64(42), user.InsBy)
	require.Equal(t, int64(42), user.UpdBy)
	require.NotEmpty(t, user.InsAt)
	require.Equal(t, user.InsAt, user.UpdAt)
	_, err := time.Parse(time.RFC3339Nano, user.InsAt)
	require.NoError(t, err)
}

func TestUser_SetTraceInfoUpdated(t *testing.T) {
	user := &User{UpdAt: "old", UpdBy: 7}
	require.NoError(t, user.SetTraceInfoUpdated(42))
	require.NotEqual(t, "old", user.UpdAt)
	require.Equal(t, int64(42), user.UpdBy)
	_, err := time.Parse(time.RFC3339Nano, user.UpdAt)
	require.NoError(t, err)
}

func TestUser_ValidateUnique(t *testing.T) {
	t.Run("value is unique", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)

		err := (&User{}).ValidateUnique(db, "username", "alice")
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("value already exists", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "email", "alice@example.com", 1)

		err := (&User{}).ValidateUnique(db, "email", "alice@example.com")
		require.EqualError(t, err, "email already exists")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		wantErr := errors.New("database unavailable")
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "users" WHERE username = $1`)).
			WithArgs("alice").WillReturnError(wantErr)

		err := (&User{}).ValidateUnique(db, "username", "alice")
		require.ErrorIs(t, err, wantErr)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUser_BeforeCreate(t *testing.T) {
	t.Run("generates ID and validates username and email", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)
		expectUniqueCount(mock, "email", "alice@example.com", 0)
		user := &User{Username: "alice", Email: "alice@example.com"}

		require.NoError(t, user.BeforeCreate(db))
		assert.NotEqual(t, uuid.Nil, user.ID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("preserves an existing ID", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)
		expectUniqueCount(mock, "email", "alice@example.com", 0)
		id := uuid.New()
		user := &User{ID: id, Username: "alice", Email: "alice@example.com"}

		require.NoError(t, user.BeforeCreate(db))
		assert.Equal(t, id, user.ID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns duplicate username error", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 1)

		err := (&User{Username: "alice", Email: "alice@example.com"}).BeforeCreate(db)
		require.EqualError(t, err, "username already exists")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns duplicate email error", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)
		expectUniqueCount(mock, "email", "alice@example.com", 1)

		err := (&User{Username: "alice", Email: "alice@example.com"}).BeforeCreate(db)
		require.EqualError(t, err, "email already exists")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestUser_BeforeUpdate(t *testing.T) {
	t.Run("validates username and email", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)
		expectUniqueCount(mock, "email", "alice@example.com", 0)

		err := (&User{Username: "alice", Email: "alice@example.com"}).BeforeUpdate(db)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns duplicate username error", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 1)

		err := (&User{Username: "alice", Email: "alice@example.com"}).BeforeUpdate(db)
		require.EqualError(t, err, "username already exists")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns duplicate email error", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)
		expectUniqueCount(mock, "email", "alice@example.com", 1)

		err := (&User{Username: "alice", Email: "alice@example.com"}).BeforeUpdate(db)
		require.EqualError(t, err, "email already exists")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
