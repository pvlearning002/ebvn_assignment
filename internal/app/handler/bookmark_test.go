package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/dto"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_bookmark "github.com/pvlearning002/ebvn_assignment/internal/app/repository/bookmark"
	"github.com/pvlearning002/ebvn_assignment/internal/app/service"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type bookmarkHandlerServiceMock struct{ mock.Mock }

func (m *bookmarkHandlerServiceMock) CreateBookmark(ctx context.Context, execUser ...int) (*model.Bookmark, error) {
	a := m.Called(ctx, execUser)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.Bookmark), a.Error(1)
}

func (m *bookmarkHandlerServiceMock) GetBookmarksPaging(ctx context.Context) (*dto.SuccessResponse[*model.BookmarkListPaging], error) {
	a := m.Called(ctx)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*dto.SuccessResponse[*model.BookmarkListPaging]), a.Error(1)
}

type bookmarkHandlerRequestMock struct {
	utils.RequestUtils
	input any
	err   error
}

type bookmarkPagingRepoStub struct {
	repo_bookmark.BookmarkRepository
	called bool
}

func (r *bookmarkPagingRepoStub) GetBookmarkPaging(_ context.Context, userOrder int, paging *model.PagingInfo) ([]*model.Bookmark, error) {
	r.called = true
	if userOrder != 1 || paging.Page != 1 || paging.Limit != 10 {
		return nil, errors.New("unexpected paging request")
	}
	return []*model.Bookmark{}, nil
}

func (r *bookmarkPagingRepoStub) GetBookmarkCount(_ context.Context, _ int) (int64, error) {
	return 0, nil
}

type bookmarkHandlerLoggerMock struct{ mock.Mock }

func (m *bookmarkHandlerLoggerMock) SetLogLevel(level string) { m.Called(level) }
func (m *bookmarkHandlerLoggerMock) GetPathFunction(skip ...int) string {
	return m.Called(skip).String(0)
}
func (m *bookmarkHandlerLoggerMock) BuildLogMessage(message string, skip ...int) string {
	return m.Called(message, skip).String(0)
}
func (m *bookmarkHandlerLoggerMock) WriteLogInfo(message string, skip ...int) {
	m.Called(message, skip)
}
func (m *bookmarkHandlerLoggerMock) WriteLogError(message string, skip ...int) {
	m.Called(message, skip)
}
func (m *bookmarkHandlerLoggerMock) WriteLogDebug(message string, skip ...int) {
	m.Called(message, skip)
}
func (m *bookmarkHandlerLoggerMock) WriteLogWarning(message string, skip ...int) {
	m.Called(message, skip)
}

var _ service.Bookmark = (*bookmarkHandlerServiceMock)(nil)
var _ utils.RequestUtils = (*bookmarkHandlerRequestMock)(nil)
var _ utils.LoggerUtils = (*bookmarkHandlerLoggerMock)(nil)

func newBookmarkHandlerForTest(svc *bookmarkHandlerServiceMock, request *bookmarkHandlerRequestMock, logger *bookmarkHandlerLoggerMock) Bookmark {
	return NewBookmarkHandler(
		svc,
		logger,
		request,
		utils.NewResponseUtils(config.ConfigError{
			ErrorTitle: "Error", ErrorInvalidInput: "Invalid input", ErrorInternalServer: "Internal server error",
			ErrorDBTitle: "Database error", ErrorDBNotDefined: "Database error not defined",
		}),
		config.Config{},
	)
}

func TestNewBookmarkHandler(t *testing.T) {
	got := newBookmarkHandlerForTest(new(bookmarkHandlerServiceMock), new(bookmarkHandlerRequestMock), new(bookmarkHandlerLoggerMock))
	require.NotNil(t, got)
	require.IsType(t, &bookmarkHandler{}, got)
}

func TestBookmarkHandler_CreateBookmark(t *testing.T) {
	gin.SetMode(gin.TestMode)
	input := &model.Bookmark{Description: "Example", Url: "https://example.com", UserId: 7}

	t.Run("calls service and returns created bookmark", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		created := input
		serviceMock.On("CreateBookmark", mock.Anything, []int(nil)).Return(created, nil).Once()
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", nil)

		newBookmarkHandlerForTest(serviceMock, new(bookmarkHandlerRequestMock), new(bookmarkHandlerLoggerMock)).CreateBookmark(ctx)

		require.Equal(t, http.StatusOK, recorder.Code)
		require.JSONEq(t, `{"message":"Bookmark added successfully","data":{"id":"00000000-0000-0000-0000-000000000000","order_no":0,"is_deleted":false,"inserted_at":"0001-01-01T00:00:00Z","inserted_by":0,"updated_at":"0001-01-01T00:00:00Z","updated_by":0,"description":"Example","url":"https://example.com","code":"","user_id":7}}`, recorder.Body.String())
		serviceMock.AssertExpectations(t)
	})

	t.Run("service error returns database error response", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		serviceMock.On("CreateBookmark", mock.Anything, []int(nil)).Return(nil, errors.New("insert failed")).Once()
		logger := new(bookmarkHandlerLoggerMock)
		logger.On("WriteLogError", "insert failed", mock.Anything).Return().Once()
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", nil)

		newBookmarkHandlerForTest(serviceMock, new(bookmarkHandlerRequestMock), logger).CreateBookmark(ctx)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.JSONEq(t, `{"error_title":"Database error","message":"Database error not defined"}`, recorder.Body.String())
		serviceMock.AssertExpectations(t)
		logger.AssertExpectations(t)
	})

	t.Run("authentication error writes only the unauthorized response", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		serviceMock.On("CreateBookmark", mock.Anything, []int(nil)).
			Run(func(args mock.Arguments) {
				ctx := args.Get(0).(*gin.Context)
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error_title": "Error", "message": "Invalid JWT token"})
			}).Return(nil, errors.New("invalid Id claim")).Once()
		logger := new(bookmarkHandlerLoggerMock)
		logger.On("WriteLogError", "invalid Id claim", mock.Anything).Return().Once()
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", nil)

		newBookmarkHandlerForTest(serviceMock, new(bookmarkHandlerRequestMock), logger).CreateBookmark(ctx)

		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		require.JSONEq(t, `{"error_title":"Error","message":"Invalid JWT token"}`, recorder.Body.String())
		serviceMock.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
}

func TestBookmarkHandler_GetBookmarksPaging(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		result     *dto.SuccessResponse[*model.BookmarkListPaging]
		err        error
		abort      bool
		wantStatus int
		wantBody   string
	}{
		{
			name:       "success",
			result:     &dto.SuccessResponse[*model.BookmarkListPaging]{Data: &model.BookmarkListPaging{Bookmarks: []*model.Bookmark{}, Count: 0}, Pagination: &dto.Pagination{Page: 1, Limit: 10}},
			wantStatus: http.StatusOK,
			wantBody:   `{"data":{"bookmarks":[],"count":0},"pagination":{"page":1,"limit":10}}`,
		},
		{
			name:       "invalid input",
			err:        &service.InvalidPagingInputError{Err: errors.New("invalid page")},
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error_title":"Error","message":"Invalid input"}`,
		},
		{
			name:       "authentication failure",
			err:        errors.New("invalid token"),
			abort:      true,
			wantStatus: http.StatusUnauthorized,
			wantBody:   `{"error_title":"Error","message":"Invalid JWT token"}`,
		},
		{
			name:       "repository failure",
			err:        errors.New("database failed"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"error_title":"Error","message":"Internal server error"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			serviceMock := new(bookmarkHandlerServiceMock)
			call := serviceMock.On("GetBookmarksPaging", mock.Anything).Return(tc.result, tc.err).Once()
			if tc.abort {
				call.Run(func(args mock.Arguments) {
					args.Get(0).(*gin.Context).AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error_title": "Error", "message": "Invalid JWT token"})
				})
			}
			logger := new(bookmarkHandlerLoggerMock)
			if tc.err != nil {
				logger.On("WriteLogError", tc.err.Error(), mock.Anything).Return().Once()
			}
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/bookmarks_list?page=1&limit=10", nil)

			newBookmarkHandlerForTest(serviceMock, new(bookmarkHandlerRequestMock), logger).GetBookmarksPaging(ctx)

			require.Equal(t, tc.wantStatus, recorder.Code)
			require.JSONEq(t, tc.wantBody, recorder.Body.String())
			serviceMock.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestBookmarkHandler_GetBookmarksPagingWithRealService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub", UserOrderKey: "order"}
	cfgError := config.ConfigError{ErrorTitle: "Error", ErrorInvalidInput: "Invalid input", ErrorAuthHeaderMissing: "Missing claims"}
	tests := []struct {
		name       string
		query      string
		auth       bool
		wantStatus int
		wantCalled bool
		wantBody   string
	}{
		{name: "valid request", query: "?page=1&limit=10", auth: true, wantStatus: http.StatusOK, wantCalled: true, wantBody: `{"data":{"bookmarks":[],"count":0},"pagination":{"page":1,"limit":10}}`},
		{name: "invalid query", query: "?page=0&limit=10", auth: true, wantStatus: http.StatusBadRequest, wantBody: `{"error_title":"Error","message":"Invalid input","details":["Page is invalid (gt)"]}`},
		{name: "missing claims", query: "?page=1&limit=10", wantStatus: http.StatusUnauthorized, wantBody: `{"error_title":"Error","message":"Missing claims"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/bookmarks_list"+tc.query, nil)
			if tc.auth {
				ctx.Set(cfg.ClaimsKey, jwt.MapClaims{"sub": uuid.New().String(), "order": float64(1)})
			}
			repo := &bookmarkPagingRepoStub{}
			request := utils.NewRequestUtils(cfg, cfgError)
			logger := utils.NewLoggerUtils()
			svc := service.NewBookmarkService(repo, nil, nil, request, logger)
			NewBookmarkHandler(svc, logger, request, utils.NewResponseUtils(cfgError), cfg).GetBookmarksPaging(ctx)

			require.Equal(t, tc.wantStatus, recorder.Code)
			require.JSONEq(t, tc.wantBody, recorder.Body.String())
			require.Equal(t, tc.wantCalled, repo.called)
		})
	}
}
