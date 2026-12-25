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

func TestBaseDBColumns_EnsureIDError(t *testing.T) {
	wantErr := errors.New("uuid v7 failed")
	prev := newUUIDV7
	newUUIDV7 = func() (uuid.UUID, error) { return uuid.Nil, wantErr }
	t.Cleanup(func() { newUUIDV7 = prev })

	b := &BaseDBColumns{}
	require.ErrorIs(t, b.EnsureID(), wantErr)
	require.Equal(t, uuid.Nil, b.ID)
}

func TestUser_SetTraceInfoInserted(t *testing.T) {
	t.Run("sets trace info and UUID v7 ID", func(t *testing.T) {
		user := &User{}
		require.NoError(t, user.SetTraceInfoInserted(42))
		require.NotEqual(t, uuid.Nil, user.ID)
		require.Equal(t, uuid.Version(7), user.ID.Version())
		require.False(t, user.IsDeleted)
		require.Equal(t, int64(42), user.InsBy)
		require.Equal(t, int64(42), user.UpdBy)
		require.False(t, user.InsAt.IsZero())
		require.Equal(t, time.UTC, user.InsAt.Location())
		require.Equal(t, user.InsAt, user.UpdAt)
	})

	t.Run("returns error when UUID v7 generation fails", func(t *testing.T) {
		wantErr := errors.New("uuid v7 failed")
		prev := newUUIDV7
		newUUIDV7 = func() (uuid.UUID, error) { return uuid.Nil, wantErr }
		t.Cleanup(func() { newUUIDV7 = prev })

		user := &User{}
		require.ErrorIs(t, user.SetTraceInfoInserted(42), wantErr)
	})
}

func TestUser_SetTraceInfoUpdated(t *testing.T) {
	oldTime := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	user := &User{BaseDBColumns: BaseDBColumns{UpdAt: oldTime, UpdBy: 7}}
	require.NoError(t, user.SetTraceInfoUpdated(42))
	require.NotEqual(t, oldTime, user.UpdAt)
	require.True(t, user.UpdAt.After(oldTime))
	require.Equal(t, time.UTC, user.UpdAt.Location())
	require.Equal(t, int64(42), user.UpdBy)
}

func TestUser_ValidateUnique(t *testing.T) {
	t.Run("value is unique", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)

		err := (&BaseDBColumns{}).ValidateUnique(db, &User{}, "username", "alice")
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("value already exists", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "email", "alice@example.com", 1)

		err := (&BaseDBColumns{}).ValidateUnique(db, &User{}, "email", "alice@example.com")
		require.EqualError(t, err, "email already exists")
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("database error", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		wantErr := errors.New("database unavailable")
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "users" WHERE username = $1`)).
			WithArgs("alice").WillReturnError(wantErr)

		err := (&BaseDBColumns{}).ValidateUnique(db, &User{}, "username", "alice")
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
		assert.Equal(t, uuid.Version(7), user.ID.Version())
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("preserves an existing ID", func(t *testing.T) {
		db, mock := newUserModelDB(t)
		expectUniqueCount(mock, "username", "alice", 0)
		expectUniqueCount(mock, "email", "alice@example.com", 0)
		id := uuid.Must(uuid.NewV7())
		user := &User{BaseDBColumns: BaseDBColumns{ID: id}, Username: "alice", Email: "alice@example.com"}

		require.NoError(t, user.BeforeCreate(db))
		assert.Equal(t, id, user.ID)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error when UUID v7 generation fails", func(t *testing.T) {
		wantErr := errors.New("uuid v7 failed")
		prev := newUUIDV7
		newUUIDV7 = func() (uuid.UUID, error) { return uuid.Nil, wantErr }
		t.Cleanup(func() { newUUIDV7 = prev })

		db, mock := newUserModelDB(t)
		err := (&User{Username: "alice", Email: "alice@example.com"}).BeforeCreate(db)
		require.ErrorIs(t, err, wantErr)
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
