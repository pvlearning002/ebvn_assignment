package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_bookmark "github.com/pvlearning002/ebvn_assignment/internal/app/repository/bookmark"
	repository_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type bookmarkServiceRepoMock struct{ mock.Mock }

func (m *bookmarkServiceRepoMock) CreateBookmark(ctx context.Context, bookmark *model.Bookmark, execUser ...int) (*model.Bookmark, error) {
	a := m.Called(ctx, bookmark, execUser)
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
func (m *bookmarkServiceRepoMock) DeleteBookmarkByOrderNo(orderNo int, execUser ...int) error {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) DeleteBookmarkHard(id uuid.UUID, execUser ...int) error {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) DeleteBookmarkHardByOrderNo(orderNo int, execUser ...int) error {
	panic("unexpected call")
}
func (m *bookmarkServiceRepoMock) GetBookmarkPaging(ctx context.Context, userOrder int, paging *model.PagingInfo) ([]*model.Bookmark, error) {
	a := m.Called(ctx, userOrder, paging)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]*model.Bookmark), a.Error(1)
}
func (m *bookmarkServiceRepoMock) GetBookmarkCount(ctx context.Context, userOrder int) (int64, error) {
	a := m.Called(ctx, userOrder)
	return a.Get(0).(int64), a.Error(1)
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

type bookmarkServiceRequestMock struct {
	utils.RequestUtils
	mock.Mock
}

func (m *bookmarkServiceRequestMock) BindInputFromRequestWithAuth(ctx *gin.Context, obj any, binder utils.BindType) (any, uuid.UUID, int, error) {
	a := m.Called(ctx, obj, binder)
	if a.Get(0) == nil {
		return nil, uuid.Nil, a.Int(2), a.Error(3)
	}
	return a.Get(0), a.Get(1).(uuid.UUID), a.Int(2), a.Error(3)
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
	got := NewBookmarkService(new(bookmarkServiceRepoMock), new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), new(bookmarkServiceRequestMock), new(bookmarkServiceLoggerMock))
	require.NotNil(t, got)
	require.IsType(t, &bookmarkService{}, got)
}

func TestBookmarkService_CreateBookmark(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	input := &model.BookmarkInput{Description: "Example", Url: "https://example.com"}

	t.Run("request authentication error", func(t *testing.T) {
		wantErr := errors.New("authentication claims are missing")
		request := new(bookmarkServiceRequestMock)
		logger := new(bookmarkServiceLoggerMock)
		request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.BookmarkInput"), mock.Anything).Return(nil, uuid.Nil, 0, wantErr).Once()

		got, err := NewBookmarkService(new(bookmarkServiceRepoMock), new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), request, logger).CreateBookmark(ctx)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		request.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("invalid bookmark input", func(t *testing.T) {
		request := new(bookmarkServiceRequestMock)
		request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.BookmarkInput"), mock.Anything).Return(map[string]any{}, uuid.New(), 7, nil).Once()
		shortener := new(bookmarkServiceShortenMock)

		got, err := NewBookmarkService(new(bookmarkServiceRepoMock), new(bookmarkServiceUserRepoMock), shortener, request, new(bookmarkServiceLoggerMock)).CreateBookmark(ctx)
		require.Nil(t, got)
		require.EqualError(t, err, "invalid bookmark input")
		request.AssertExpectations(t)
		shortener.AssertNotCalled(t, "CreateShortenLink", mock.Anything, mock.Anything)
	})

	t.Run("shortener error", func(t *testing.T) {
		wantErr := errors.New("shortening failed")
		shortener := new(bookmarkServiceShortenMock)
		repo := new(bookmarkServiceRepoMock)
		request := new(bookmarkServiceRequestMock)
		logger := new(bookmarkServiceLoggerMock)
		request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.BookmarkInput"), mock.Anything).Return(input, uuid.New(), 7, nil).Once()
		shortener.On("CreateShortenLink", ctx, input.Url).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), shortener, request, logger).CreateBookmark(ctx)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertNotCalled(t, "CreateBookmark", mock.Anything, mock.Anything, mock.Anything)
		request.AssertExpectations(t)
		shortener.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("insert failed")
		shortener := new(bookmarkServiceShortenMock)
		repo := new(bookmarkServiceRepoMock)
		request := new(bookmarkServiceRequestMock)
		logger := new(bookmarkServiceLoggerMock)
		request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.BookmarkInput"), mock.Anything).Return(input, uuid.New(), 7, nil).Once()
		shortener.On("CreateShortenLink", ctx, input.Url).Return(&model.ShortenLinkOutput{KeyCode: "abc"}, nil).Once()
		repo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *model.Bookmark) bool {
			return b.Description == input.Description && b.Url == input.Url && b.UserId == 7 && b.Code == "abc"
		}), []int{7}).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), shortener, request, logger).CreateBookmark(ctx)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		request.AssertExpectations(t)
		shortener.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("success uses authenticated user order", func(t *testing.T) {
		shortener := new(bookmarkServiceShortenMock)
		repo := new(bookmarkServiceRepoMock)
		request := new(bookmarkServiceRequestMock)
		created := &model.Bookmark{Description: input.Description, Url: input.Url, UserId: 7}
		request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.BookmarkInput"), mock.Anything).Return(input, uuid.New(), 7, nil).Once()
		shortener.On("CreateShortenLink", ctx, input.Url).Return(&model.ShortenLinkOutput{KeyCode: "abc"}, nil).Once()
		repo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *model.Bookmark) bool {
			return b.Description == input.Description && b.Url == input.Url && b.UserId == 7 && b.Code == "abc"
		}), []int{7}).Return(created, nil).Once()

		got, err := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), shortener, request, new(bookmarkServiceLoggerMock)).CreateBookmark(ctx)
		require.NoError(t, err)
		require.Same(t, created, got)
		repo.AssertExpectations(t)
		request.AssertExpectations(t)
		shortener.AssertExpectations(t)
	})
}

func TestBookmarkService_CreateBookmarkWithRealRequestBinding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub", UserOrderKey: "order"}
	userID := uuid.New()
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "valid request", body: `{"description":"hjjjhjh","url":"https://translate.google.com.my/?sl=en&tl=vi&op=translate"}`},
		{name: "malformed JSON", body: `{`, wantErr: true},
		{name: "invalid URL", body: `{"description":"jhjhjhj","url":"not-a-url"}`, wantErr: true},
		{name: "missing description", body: `{"url":"https://translate.google.com.my/"}`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", strings.NewReader(tc.body))
			ctx.Set(cfg.ClaimsKey, jwt.MapClaims{"sub": userID.String(), "order": float64(1)})
			repo := new(bookmarkServiceRepoMock)
			shortener := new(bookmarkServiceShortenMock)
			if !tc.wantErr {
				shortener.On("CreateShortenLink", ctx, "https://translate.google.com.my/?sl=en&tl=vi&op=translate").Return(&model.ShortenLinkOutput{KeyCode: "abc"}, nil).Once()
				repo.On("CreateBookmark", ctx, mock.MatchedBy(func(b *model.Bookmark) bool {
					return b.Description == "hjjjhjh" && b.Url == "https://translate.google.com.my/?sl=en&tl=vi&op=translate" && b.UserId == 1 && b.Code == "abc"
				}), []int{1}).Return(&model.Bookmark{Description: "hjjjhjh", Url: "https://translate.google.com.my/?sl=en&tl=vi&op=translate", UserId: 1, Code: "abc"}, nil).Once()
			}
			service := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), shortener, utils.NewRequestUtils(cfg, config.ConfigError{}), new(bookmarkServiceLoggerMock))
			got, err := service.CreateBookmark(ctx)
			if tc.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
				shortener.AssertNotCalled(t, "CreateShortenLink", mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "CreateBookmark", mock.Anything, mock.Anything, mock.Anything)
			} else {
				require.NoError(t, err)
				require.Equal(t, "hjjjhjh", got.Description)
				repo.AssertExpectations(t)
				shortener.AssertExpectations(t)
			}
		})
	}
}

func TestBookmarkService_CreateBookmarkRejectsNonGinContext(t *testing.T) {
	service := NewBookmarkService(
		new(bookmarkServiceRepoMock),
		new(bookmarkServiceUserRepoMock),
		new(bookmarkServiceShortenMock),
		new(bookmarkServiceRequestMock),
		new(bookmarkServiceLoggerMock),
	)

	got, err := service.CreateBookmark(context.Background())
	require.Nil(t, got)
	require.EqualError(t, err, "request context is not a gin context")
}

func TestBookmarkService_GetBookmarksPaging(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub", UserOrderKey: "order"}
	tests := []struct {
		name       string
		query      string
		wantSearch string
		wantErr    bool
	}{
		{name: "without search", query: "?page=1&limit=10"},
		{name: "with search", query: "?page=1&limit=10&search=hello", wantSearch: "hello"},
		{name: "invalid page", query: "?page=0&limit=10", wantErr: true},
		{name: "limit too high", query: "?page=1&limit=51", wantErr: true},
		{name: "invalid page type", query: "?page=abc&limit=10", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/bookmarks_list"+tc.query, nil)
			ctx.Set(cfg.ClaimsKey, jwt.MapClaims{"sub": uuid.New().String(), "order": float64(1)})
			repo := new(bookmarkServiceRepoMock)
			if !tc.wantErr {
				repo.On("GetBookmarkPaging", ctx, 1, &model.PagingInfo{Page: 1, Limit: 10, Search: tc.wantSearch}).
					Return([]*model.Bookmark{{Description: "example"}}, nil).Once()
				repo.On("GetBookmarkCount", ctx, 1).Return(int64(1), nil).Once()
			}
			svc := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), utils.NewRequestUtils(cfg, config.ConfigError{}), new(bookmarkServiceLoggerMock))

			got, err := svc.GetBookmarksPaging(ctx)
			if tc.wantErr {
				var inputErr *InvalidPagingInputError
				require.ErrorAs(t, err, &inputErr)
				require.EqualError(t, err, inputErr.Err.Error())
				require.Equal(t, inputErr.Err, errors.Unwrap(err))
				require.Nil(t, got)
				repo.AssertNotCalled(t, "GetBookmarkPaging", mock.Anything, mock.Anything, mock.Anything)
				repo.AssertNotCalled(t, "GetBookmarkCount", mock.Anything, mock.Anything)
			} else {
				require.NoError(t, err)
				require.Equal(t, "example", got.Data.Bookmarks[0].Description)
				require.EqualValues(t, 1, got.Data.Count)
				require.Equal(t, 1, got.Pagination.Page)
				require.Equal(t, 10, got.Pagination.Limit)
				require.EqualValues(t, 1, got.Pagination.Total)
				repo.AssertExpectations(t)
			}
		})
	}
}

func TestBookmarkService_GetBookmarksPagingErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Run("non-Gin context", func(t *testing.T) {
		svc := NewBookmarkService(new(bookmarkServiceRepoMock), new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), new(bookmarkServiceRequestMock), new(bookmarkServiceLoggerMock))
		result, err := svc.GetBookmarksPaging(context.Background())
		require.Nil(t, result)
		require.EqualError(t, err, "request context is not a gin context")
	})
	t.Run("unexpected input type", func(t *testing.T) {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		request := new(bookmarkServiceRequestMock)
		request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.PagingInfo"), mock.Anything).
			Return(map[string]any{}, uuid.New(), 7, nil).Once()
		repo := new(bookmarkServiceRepoMock)
		svc := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), request, new(bookmarkServiceLoggerMock))
		result, err := svc.GetBookmarksPaging(ctx)
		require.Nil(t, result)
		require.EqualError(t, err, "invalid bookmark input")
		repo.AssertNotCalled(t, "GetBookmarkPaging", mock.Anything, mock.Anything, mock.Anything)
		request.AssertExpectations(t)
	})
	for _, stage := range []string{"list", "count"} {
		t.Run(stage+" database error", func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			paging := &model.PagingInfo{Page: 1, Limit: 10}
			request := new(bookmarkServiceRequestMock)
			request.On("BindInputFromRequestWithAuth", ctx, mock.AnythingOfType("*model.PagingInfo"), mock.Anything).
				Return(paging, uuid.New(), 7, nil).Once()
			wantErr := errors.New(stage + " failed")
			repo := new(bookmarkServiceRepoMock)
			if stage == "list" {
				repo.On("GetBookmarkPaging", ctx, 7, paging).Return(nil, wantErr).Once()
			} else {
				repo.On("GetBookmarkPaging", ctx, 7, paging).Return([]*model.Bookmark{}, nil).Once()
				repo.On("GetBookmarkCount", ctx, 7).Return(int64(0), wantErr).Once()
			}
			svc := NewBookmarkService(repo, new(bookmarkServiceUserRepoMock), new(bookmarkServiceShortenMock), request, new(bookmarkServiceLoggerMock))
			result, err := svc.GetBookmarksPaging(ctx)
			require.Nil(t, result)
			require.ErrorIs(t, err, wantErr)
			if stage == "list" {
				repo.AssertNotCalled(t, "GetBookmarkCount", mock.Anything, mock.Anything)
			}
			repo.AssertExpectations(t)
			request.AssertExpectations(t)
		})
	}
}
