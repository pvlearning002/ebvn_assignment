package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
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

type bookmarkHandlerRequestMock struct {
	utils.RequestUtils
	input any
	err   error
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
			ErrorTitle: "Error", ErrorInvalidInput: "Invalid input",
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
