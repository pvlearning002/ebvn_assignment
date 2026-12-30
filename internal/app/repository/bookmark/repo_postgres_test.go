package repository_bookmark

import (
	"context"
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

type bookmarkPostgresClientMock struct {
	db    *gorm.DB
	dbErr error
}

func (m bookmarkPostgresClientMock) GetDB() (*gorm.DB, error) { return m.db, m.dbErr }
func (bookmarkPostgresClientMock) GetDNS() string             { return "" }
func (bookmarkPostgresClientMock) GetConfigDB() *config.ConfigPostgres {
	return nil
}
func (bookmarkPostgresClientMock) OpenDB() error  { return nil }
func (bookmarkPostgresClientMock) CloseDB() error { return nil }
func (bookmarkPostgresClientMock) PingDB() error  { return nil }
func (bookmarkPostgresClientMock) MigrateDBPostgres(string, utils.MigrationCategory, int) error {
	return nil
}

func newMockBookmarkRepository(t *testing.T) (BookmarkRepository, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{
		SkipDefaultTransaction: true,
	})
	require.NoError(t, err)
	logger := utils.NewLoggerUtils()
	repo := NewBookmarkRepositoryPostgres(bookmarkPostgresClientMock{db: db}, &logger, nil, nil)
	return repo, mock
}

func TestNewBookmarkRepositoryPostgres(t *testing.T) {
	repo, _ := newMockBookmarkRepository(t)
	require.NotNil(t, repo)
	assert.IsType(t, &BookmarkRepositoryPostgresImpl{}, repo)
}

func TestBookmarkRepositoryPostgres_GetBookmarkPaging(t *testing.T) {
	query := regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE user_id = $1 ORDER BY order_no DESC LIMIT $2 OFFSET $3`)
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockBookmarkRepository(t)
		id := uuid.New()
		mock.ExpectQuery(query).WithArgs(7, 10, 10).
			WillReturnRows(sqlmock.NewRows([]string{"id", "description", "user_id"}).AddRow(id, "Example", 7))

		got, err := repo.GetBookmarkPaging(context.Background(), 7, &model.PagingInfo{Page: 2, Limit: 10})
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, id, got[0].ID)
		assert.Equal(t, "Example", got[0].Description)
		assert.Equal(t, 7, got[0].UserId)
		require.NoError(t, mock.ExpectationsWereMet())
	})
	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockBookmarkRepository(t)
		wantErr := errors.New("list failed")
		mock.ExpectQuery(query).WithArgs(7, 10, 10).WillReturnError(wantErr)

		got, err := repo.GetBookmarkPaging(context.Background(), 7, &model.PagingInfo{Page: 2, Limit: 10})
		assert.Nil(t, got)
		assert.ErrorIs(t, err, wantErr)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestBookmarkRepositoryPostgres_GetBookmarkCount(t *testing.T) {
	query := regexp.QuoteMeta(`SELECT count(*) FROM "bookmarks" WHERE user_id = $1`)
	t.Run("success", func(t *testing.T) {
		repo, mock := newMockBookmarkRepository(t)
		mock.ExpectQuery(query).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(12))

		got, err := repo.GetBookmarkCount(context.Background(), 7)
		require.NoError(t, err)
		assert.EqualValues(t, 12, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})
	t.Run("database error", func(t *testing.T) {
		repo, mock := newMockBookmarkRepository(t)
		wantErr := errors.New("count failed")
		mock.ExpectQuery(query).WithArgs(7).WillReturnError(wantErr)

		got, err := repo.GetBookmarkCount(context.Background(), 7)
		assert.Zero(t, got)
		assert.ErrorIs(t, err, wantErr)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestBookmarkRepositoryPostgres_CreateBookmark(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	bookmark := &model.Bookmark{Description: "Example", Url: "https://example.com", Code: "example", UserId: 7}
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "bookmarks"`)).
		WillReturnRows(sqlmock.NewRows([]string{"order_no"}).AddRow(1))

	got, err := repo.CreateBookmark(context.Background(), bookmark, 42)
	require.NoError(t, err)
	require.Same(t, bookmark, got)
	assert.NotEqual(t, uuid.Nil, got.ID)
	assert.Equal(t, "Example", got.Description)
	assert.Equal(t, int64(42), got.InsBy)
	assert.Equal(t, int64(42), got.UpdBy)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_CreateBookmarkDatabaseError(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	wantErr := errors.New("insert failed")
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "bookmarks"`)).WillReturnError(wantErr)

	got, err := repo.CreateBookmark(context.Background(), &model.Bookmark{Url: "https://example.com"})
	assert.Nil(t, got)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_GetBookmarkByID(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 AND is_deleted = $2 ORDER BY "bookmarks"."id" LIMIT $3`)).
		WithArgs(id, false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "description", "url", "code"}).AddRow(id, "Example", "https://example.com", "example"))

	got, err := repo.GetBookmarkByID(id)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, "Example", got.Description)
	assert.Equal(t, "https://example.com", got.Url)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_GetBookmarkByIDNotFound(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 AND is_deleted = $2 ORDER BY "bookmarks"."id" LIMIT $3`)).
		WithArgs(id, false, 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	got, err := repo.GetBookmarkByID(id)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_GetBookmarkByOrderNo(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 AND is_deleted = $2 ORDER BY "bookmarks"."id" LIMIT $3`)).
		WithArgs(42, false, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no", "description", "url", "code"}).AddRow(id, 42, "Example", "https://example.com", "example"))

	got, err := repo.GetBookmarkByOrderNo(42)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, 42, got.OrderNo)
	assert.Equal(t, "Example", got.Description)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_GetBookmarkByOrderNoNotFound(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 AND is_deleted = $2 ORDER BY "bookmarks"."id" LIMIT $3`)).
		WithArgs(999, false, 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_no"}))

	got, err := repo.GetBookmarkByOrderNo(999)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_UpdateBookmark(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	bookmark := &model.Bookmark{BaseDBColumns: model.BaseDBColumns{ID: uuid.Must(uuid.NewV7())}, Description: "Updated", Url: "https://example.com", Code: "example", UserId: 7}
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "bookmarks"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.UpdateBookmark(bookmark, 42))
	assert.Equal(t, int64(42), bookmark.UpdBy)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_UpdateBookmarkDatabaseError(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	wantErr := errors.New("update failed")
	bookmark := &model.Bookmark{BaseDBColumns: model.BaseDBColumns{ID: uuid.Must(uuid.NewV7())}}
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "bookmarks"`)).WillReturnError(wantErr)

	err := repo.UpdateBookmark(bookmark)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmark(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "description", "url", "code", "is_deleted"}).AddRow(id, "Example", "https://example.com", "example", false))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "bookmarks"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteBookmark(id, 42))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkNotFound(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(id, 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	err := repo.DeleteBookmark(id)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkDatabaseError(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	wantErr := errors.New("update failed")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "is_deleted"}).AddRow(id, false))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "bookmarks"`)).WillReturnError(wantErr)

	err := repo.DeleteBookmark(id, 42)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkByOrderNo(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(42, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no", "is_deleted"}).AddRow(id, 42, false))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "bookmarks"`)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteBookmarkByOrderNo(42, 7))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkByOrderNoNotFound(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(42, 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_no"}))

	err := repo.DeleteBookmarkByOrderNo(42)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkByOrderNoDatabaseError(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	wantErr := errors.New("update failed")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(42, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no", "is_deleted"}).AddRow(id, 42, false))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "bookmarks"`)).WillReturnError(wantErr)

	err := repo.DeleteBookmarkByOrderNo(42, 7)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkHard(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "description", "url", "code"}).AddRow(id, "Example", "https://example.com", "example"))
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "bookmarks" WHERE "bookmarks"."id" = $1`)).
		WithArgs(id).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteBookmarkHard(id, 42))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkHardNotFound(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(id, 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	err := repo.DeleteBookmarkHard(id)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkHardDatabaseError(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	wantErr := errors.New("delete failed")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE id = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(id, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(id))
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "bookmarks" WHERE "bookmarks"."id" = $1`)).
		WithArgs(id).WillReturnError(wantErr)

	err := repo.DeleteBookmarkHard(id)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkHardByOrderNo(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(42, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no"}).AddRow(id, 42))
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "bookmarks" WHERE "bookmarks"."id" = $1`)).
		WithArgs(id).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, repo.DeleteBookmarkHardByOrderNo(42, 7))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkHardByOrderNoNotFound(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(42, 1).WillReturnRows(sqlmock.NewRows([]string{"id", "order_no"}))

	err := repo.DeleteBookmarkHardByOrderNo(42)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestBookmarkRepositoryPostgres_DeleteBookmarkHardByOrderNoDatabaseError(t *testing.T) {
	repo, mock := newMockBookmarkRepository(t)
	id := uuid.Must(uuid.NewV7())
	wantErr := errors.New("delete failed")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "bookmarks" WHERE order_no = $1 ORDER BY "bookmarks"."id" LIMIT $2`)).
		WithArgs(42, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "order_no"}).AddRow(id, 42))
	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM "bookmarks" WHERE "bookmarks"."id" = $1`)).
		WithArgs(id).WillReturnError(wantErr)

	err := repo.DeleteBookmarkHardByOrderNo(42)
	assert.ErrorIs(t, err, wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}
