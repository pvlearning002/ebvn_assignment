package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/app/service"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type bookmarkHandlerServiceMock struct{ mock.Mock }

func (m *bookmarkHandlerServiceMock) CreateBookmark(ctx context.Context, input *model.BookmarkInput, userID uuid.UUID, execUser ...int) (*model.Bookmark, error) {
	a := m.Called(ctx, input, userID, execUser)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.Bookmark), a.Error(1)
}

type bookmarkHandlerRequestMock struct {
	utils.RequestUtils
	input  any
	userID uuid.UUID
	err    error
}

func (m *bookmarkHandlerRequestMock) BindInputFromRequestWithAuth(_ *gin.Context, _ utils.BindType) (any, uuid.UUID, error) {
	return m.input, m.userID, m.err
}

func (m *bookmarkHandlerRequestMock) BindBody(_ *gin.Context, target any) error {
	if m.err != nil {
		return m.err
	}
	bookmarkInput, ok := target.(*model.BookmarkInput)
	if !ok {
		return errors.New("unexpected request target")
	}
	*bookmarkInput = *(m.input.(*model.BookmarkInput))
	return nil
}

func (m *bookmarkHandlerRequestMock) GetIdFromRequest(_ *gin.Context) (uuid.UUID, error) {
	return m.userID, m.err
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
	userID := uuid.New()
	input := &model.BookmarkInput{Description: "Example", Url: "https://example.com"}

	t.Run("binding error returns without calling service", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		wantErr := errors.New("invalid request")
		request := &bookmarkHandlerRequestMock{err: wantErr}
		logger := new(bookmarkHandlerLoggerMock)
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", strings.NewReader("{"))

		newBookmarkHandlerForTest(serviceMock, request, logger).CreateBookmark(ctx)

		require.Equal(t, http.StatusBadRequest, recorder.Code)
		require.JSONEq(t, `{"error_title":"Error","message":"Invalid input"}`, recorder.Body.String())
		serviceMock.AssertNotCalled(t, "CreateBookmark", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		logger.AssertExpectations(t)
	})

	t.Run("missing claims returns unauthorized without calling service", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub"}
		cfgErr := config.ConfigError{ErrorTitle: "Error", ErrorAuthHeaderMissing: "Authorization header is missing"}
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", strings.NewReader(`{"description":"Example","url":"https://example.com"}`))

		handler := NewBookmarkHandler(serviceMock, new(bookmarkHandlerLoggerMock), utils.NewRequestUtils(cfg, cfgErr), utils.NewResponseUtils(cfgErr), cfg)
		handler.CreateBookmark(ctx)

		require.Equal(t, http.StatusUnauthorized, recorder.Code)
		require.JSONEq(t, `{"error_title":"Error","message":"Authorization header is missing"}`, recorder.Body.String())
		require.True(t, ctx.IsAborted())
		serviceMock.AssertNotCalled(t, "CreateBookmark", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("passes input and authenticated user to service", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		request := &bookmarkHandlerRequestMock{input: input, userID: userID}
		created := &model.Bookmark{Description: input.Description, Url: input.Url, UserId: 7}
		serviceMock.On("CreateBookmark", mock.Anything, input, userID, []int(nil)).Return(created, nil).Once()
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", strings.NewReader(`{"description":"Example","url":"https://example.com"}`))

		newBookmarkHandlerForTest(serviceMock, request, new(bookmarkHandlerLoggerMock)).CreateBookmark(ctx)

		require.Equal(t, http.StatusOK, recorder.Code)
		require.JSONEq(t, `{"id":"00000000-0000-0000-0000-000000000000","order_no":0,"is_deleted":false,"inserted_at":"0001-01-01T00:00:00Z","inserted_by":0,"updated_at":"0001-01-01T00:00:00Z","updated_by":0,"description":"Example","url":"https://example.com","code":"","user_id":7}`, recorder.Body.String())
		serviceMock.AssertExpectations(t)
	})

	t.Run("service error returns database error response", func(t *testing.T) {
		serviceMock := new(bookmarkHandlerServiceMock)
		request := &bookmarkHandlerRequestMock{input: input, userID: userID}
		serviceMock.On("CreateBookmark", mock.Anything, input, userID, []int(nil)).Return(nil, errors.New("insert failed")).Once()
		logger := new(bookmarkHandlerLoggerMock)
		logger.On("WriteLogError", "insert failed", mock.Anything).Return().Once()
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/bookmarks", nil)

		newBookmarkHandlerForTest(serviceMock, request, logger).CreateBookmark(ctx)

		require.Equal(t, http.StatusInternalServerError, recorder.Code)
		require.JSONEq(t, `{"error_title":"Database error","message":"Database error not defined"}`, recorder.Body.String())
		serviceMock.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
}
