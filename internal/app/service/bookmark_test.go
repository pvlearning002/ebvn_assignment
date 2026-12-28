package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_bookmark "github.com/pvlearning002/ebvn_assignment/internal/app/repository/bookmark"
	repository_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type bookmarkServiceRepoMock struct{ mock.Mock }

func (m *bookmarkServiceRepoMock) CreateBookmark(bookmark *model.Bookmark, execUser ...int) (*model.Bookmark, error) {
	a := m.Called(bookmark, execUser)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.Bookmark), a.Error(1)
}
func (m *bookmarkServiceRepoMock) GetBookmarkByID(id uuid.UUID) (*model.Bookmark, error) {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) GetBookmarkByOrderNo(orderNo int) (*model.Bookmark, error) {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) UpdateBookmark(bookmark *model.Bookmark, execUser ...int) error {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) DeleteBookmark(id uuid.UUID, execUser ...int) error {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) DeleteBookmarkHard(id uuid.UUID, execUser ...int) error {
	panic("unexpected call")
}

type bookmarkServiceUserRepoMock struct {
	repository_user.UserRepository
	mock.Mock
}

func (m *bookmarkServiceUserRepoMock) GetUserByID(id uuid.UUID) (*model.User, error) {
	a := m.Called(id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}

type bookmarkServiceShortenMock struct {
	ShortenURL
	mock.Mock
}

func (m *bookmarkServiceShortenMock) CreateShortenLink(ctx context.Context, url string) (*model.ShortenLinkOutput, error) {
	a := m.Called(ctx, url)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.ShortenLinkOutput), a.Error(1)
}

type bookmarkServiceLoggerMock struct{ mock.Mock }

func (m *bookmarkServiceLoggerMock) SetLogLevel(level string) { m.Called(level) }
func (m *bookmarkServiceLoggerMock) GetPathFunction(skip ...int) string {
	return m.Called(skip).String(0)
}
func (m *bookmarkServiceLoggerMock) BuildLogMessage(message string, skip ...int) string {
	return m.Called(message, skip).String(0)
}
func (m *bookmarkServiceLoggerMock) WriteLogInfo(message string, skip ...int) {
	m.Called(message, skip)
}
func (m *bookmarkServiceLoggerMock) WriteLogError(message string, skip ...int) {
	m.Called(message, skip)
}
func (m *bookmarkServiceLoggerMock) WriteLogDebug(message string, skip ...int) {
	m.Called(message, skip)
}
func (m *bookmarkServiceLoggerMock) WriteLogWarning(message string, skip ...int) {
	m.Called(message, skip)
}

var _ repo_bookmark.BookmarkRepository = (*bookmarkServiceRepoMock)(nil)
var _ repository_user.UserRepository = (*bookmarkServiceUserRepoMock)(nil)
var _ ShortenURL = (*bookmarkServiceShortenMock)(nil)
var _ utils.LoggerUtils = (*bookmarkServiceLoggerMock)(nil)

func TestNewBookmarkService(t *testing.T) {
	got := NewBookmarkService(new(bookmarkServiceRepoMock), new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), new(bookmarkServiceLoggerMock))
	require.NotNil(t, got)
	require.IsType(t, &bookmarkService{}, got)
}

func TestBookmarkService_CreateBookmark(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	input := &model.BookmarkInput{Description: "Example", Url: "https://example.com"}

	t.Run("user repository error", func(t *testing.T) {
		wantErr := errors.New("user lookup failed")
		userRepo := new(bookmarkServiceUserRepoMock)
		logger := new(bookmarkServiceLoggerMock)
		userRepo.On("GetUserByID", userID).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := NewBookmarkService(new(bookmarkServiceRepoMock), userRepo, new(bookmarkServiceShortenMock), logger).CreateBookmark(ctx, input, userID)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		userRepo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("shortener error", func(t *testing.T) {
		wantErr := errors.New("shortening failed")
		userRepo := new(bookmarkServiceUserRepoMock)
		shortener := new(bookmarkServiceShortenMock)
		repo := new(bookmarkServiceRepoMock)
		logger := new(bookmarkServiceLoggerMock)
		userRepo.On("GetUserByID", userID).Return(&model.User{BaseDBColumns: model.BaseDBColumns{OrderNo: 7}}, nil).Once()
		shortener.On("CreateShortenLink", ctx, input.Url).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := NewBookmarkService(repo, userRepo, shortener, logger).CreateBookmark(ctx, input, userID)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertNotCalled(t, "CreateBookmark", mock.Anything, mock.Anything)
		userRepo.AssertExpectations(t)
		shortener.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("insert failed")
		userRepo := new(bookmarkServiceUserRepoMock)
		shortener := new(bookmarkServiceShortenMock)
		repo := new(bookmarkServiceRepoMock)
		logger := new(bookmarkServiceLoggerMock)
		userRepo.On("GetUserByID", userID).Return(&model.User{BaseDBColumns: model.BaseDBColumns{OrderNo: 7}}, nil).Once()
		shortener.On("CreateShortenLink", ctx, input.Url).Return(&model.ShortenLinkOutput{}, nil).Once()
		repo.On("CreateBookmark", mock.MatchedBy(func(b *model.Bookmark) bool {
			return b.Description == input.Description && b.Url == input.Url && b.UserId == 7
		}), []int(nil)).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := NewBookmarkService(repo, userRepo, shortener, logger).CreateBookmark(ctx, input, userID)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		userRepo.AssertExpectations(t)
		shortener.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("success and forwards executor user", func(t *testing.T) {
		userRepo := new(bookmarkServiceUserRepoMock)
		shortener := new(bookmarkServiceShortenMock)
		repo := new(bookmarkServiceRepoMock)
		created := &model.Bookmark{Description: input.Description, Url: input.Url, UserId: 7}
		userRepo.On("GetUserByID", userID).Return(&model.User{BaseDBColumns: model.BaseDBColumns{OrderNo: 7}}, nil).Once()
		shortener.On("CreateShortenLink", ctx, input.Url).Return(&model.ShortenLinkOutput{KeyCode: "abc"}, nil).Once()
		repo.On("CreateBookmark", mock.MatchedBy(func(b *model.Bookmark) bool {
			return b.Description == input.Description && b.Url == input.Url && b.UserId == 7
		}), []int{42}).Return(created, nil).Once()

		got, err := NewBookmarkService(repo, userRepo, shortener, new(bookmarkServiceLoggerMock)).CreateBookmark(ctx, input, userID, 42)
		require.NoError(t, err)
		require.Same(t, created, got)
		repo.AssertExpectations(t)
		userRepo.AssertExpectations(t)
		shortener.AssertExpectations(t)
	})
}
