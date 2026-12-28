package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/app/service"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type userHandlerServiceMock struct{ mock.Mock }

func (m *userHandlerServiceMock) CreateUser(u *model.User, execUser ...int) (*model.User, error) {
	a := m.Called(u, execUser)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}

func (m *userHandlerServiceMock) Login(username, password string) (model.UserLoginResponse, error) {
	a := m.Called(username, password)
	if a.Get(0) == nil {
		return model.UserLoginResponse{}, a.Error(1)
	}
	return a.Get(0).(model.UserLoginResponse), a.Error(1)
}

func (m *userHandlerServiceMock) GetUserById(id uuid.UUID) (*model.User, error) {
	a := m.Called(id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}

func (m *userHandlerServiceMock) InitAdminUser() (*model.User, error) {
	a := m.Called()
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}

type userHandlerLoggerMock struct{ mock.Mock }

func (m *userHandlerLoggerMock) SetLogLevel(s string)               { m.Called(s) }
func (m *userHandlerLoggerMock) GetPathFunction(skip ...int) string { return m.Called(skip).String(0) }
func (m *userHandlerLoggerMock) BuildLogMessage(s string, skip ...int) string {
	return m.Called(s, skip).String(0)
}
func (m *userHandlerLoggerMock) WriteLogInfo(s string, skip ...int)    { m.Called(s, skip) }
func (m *userHandlerLoggerMock) WriteLogError(s string, skip ...int)   { m.Called(s, skip) }
func (m *userHandlerLoggerMock) WriteLogDebug(s string, skip ...int)   { m.Called(s, skip) }
func (m *userHandlerLoggerMock) WriteLogWarning(s string, skip ...int) { m.Called(s, skip) }

var _ service.User = (*userHandlerServiceMock)(nil)
var _ utils.LoggerUtils = (*userHandlerLoggerMock)(nil)

func TestNewUserHandler(t *testing.T) {
	cfgErr := config.ConfigError{}
	got := NewUserHandler(
		new(userHandlerServiceMock),
		new(userHandlerLoggerMock),
		utils.NewRequestUtils(config.Config{}, cfgErr),
		utils.NewResponseUtils(cfgErr),
		config.Config{},
	)
	require.NotNil(t, got)
	require.IsType(t, &userHandler{}, got)
}

func TestUserHandler_RegisterUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name, body string
		setup      func(*userHandlerServiceMock, *userHandlerLoggerMock)
		status     int
		bodyWant   string
	}{
		{name: "invalid JSON", body: `{"username":`, status: http.StatusBadRequest, bodyWant: `{"error_title":"Error","message":"Invalid input"}`, setup: func(_ *userHandlerServiceMock, l *userHandlerLoggerMock) {
			l.On("WriteLogError", mock.Anything, mock.Anything).Return().Once()
		}},
		{name: "missing required fields", body: `{}`, status: http.StatusBadRequest, bodyWant: `{"error_title":"Error","message":"Invalid input","details":["Username is invalid (required)","Password is invalid (required)"]}`, setup: func(_ *userHandlerServiceMock, l *userHandlerLoggerMock) {
			l.On("WriteLogError", mock.Anything, mock.Anything).Return().Once()
		}},
		{name: "service error", body: `{"username":"alice","password":"secret"}`, status: http.StatusInternalServerError, bodyWant: `{"error_title":"Database error","message":"Database error not defined"}`, setup: func(s *userHandlerServiceMock, l *userHandlerLoggerMock) {
			err := errors.New("insert failed")
			s.On("CreateUser", mock.MatchedBy(func(u *model.User) bool { return u.Username == "alice" && u.Password == "secret" }), mock.Anything).Return(nil, err).Once()
			l.On("WriteLogError", err.Error(), mock.Anything).Return().Once()
		}},
		{name: "success", body: `{"username":"alice","password":"secret","email":"alice@example.com","first_name":"Alice"}`, status: http.StatusOK, bodyWant: `{"id":"00000000-0000-0000-0000-000000000001","order_no":7,"username":"alice","email":"alice@example.com","first_name":"Alice","middle_name":"","last_name":""}`, setup: func(s *userHandlerServiceMock, _ *userHandlerLoggerMock) {
			u := &model.User{BaseDBColumns: model.BaseDBColumns{ID: uuid.MustParse("00000000-0000-0000-0000-000000000001"), OrderNo: 7}, Username: "alice", Password: "hashed", Email: "alice@example.com", FName: "Alice"}
			s.On("CreateUser", mock.MatchedBy(func(got *model.User) bool {
				return got.Username == "alice" && got.Password == "secret" && got.Email == "alice@example.com" && got.FName == "Alice" && got.MName == "" && got.LName == ""
			}), mock.Anything).Return(u, nil).Once()
		}},
	}
	cfg := config.ConfigError{
		ErrorTitle: "Error", ErrorInvalidInput: "Invalid input",
		ErrorInvalidUsernameOrPassword: "Invalid username or password",
		ErrorDBTitle:                   "Database error", ErrorDBNotDefined: "Database error not defined",
		ErrorDBUsernameExists: "username already exists", ErrorDBEmailExists: "email already exists",
		ErrorDBRecordNotFound: "record not found",
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, l := new(userHandlerServiceMock), new(userHandlerLoggerMock)
			tc.setup(s, l)
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/users/register", strings.NewReader(tc.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			NewUserHandler(s, l, utils.NewRequestUtils(config.Config{}, cfg), utils.NewResponseUtils(cfg), config.Config{}).RegisterUser(ctx)
			require.Equal(t, tc.status, rec.Code)
			require.JSONEq(t, tc.bodyWant, rec.Body.String())
			s.AssertExpectations(t)
			l.AssertExpectations(t)
		})
	}
}

func TestUserHandler_LoginUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.ConfigError{
		ErrorTitle: "Error", ErrorInvalidInput: "Invalid input",
		ErrorInvalidUsernameOrPassword: "Invalid username or password",
		ErrorDBTitle:                   "Database error", ErrorDBNotDefined: "Database error not defined",
		ErrorDBUsernameExists: "username already exists", ErrorDBEmailExists: "email already exists",
		ErrorDBRecordNotFound: "record not found",
	}
	tests := []struct {
		name, body string
		setup      func(*userHandlerServiceMock, *userHandlerLoggerMock)
		status     int
		bodyWant   string
	}{
		{
			name: "invalid JSON", body: `{"username":`, status: http.StatusBadRequest,
			bodyWant: `{"error_title":"Error","message":"Invalid input"}`,
			setup: func(_ *userHandlerServiceMock, logger *userHandlerLoggerMock) {
				logger.On("WriteLogError", mock.Anything, mock.Anything).Return().Once()
			},
		},
		{
			name: "service error", body: `{"username":"alice","password":"secret"}`,
			status:   http.StatusUnauthorized,
			bodyWant: `{"error_title":"Error","message":"Invalid username or password"}`,
			setup: func(s *userHandlerServiceMock, logger *userHandlerLoggerMock) {
				err := errors.New("login failed")
				s.On("Login", "alice", "secret").Return(model.UserLoginResponse{}, err).Once()
				logger.On("WriteLogError", err.Error(), mock.Anything).Return().Once()
			},
		},
		{
			name: "success", body: `{"username":"alice","password":"secret"}`,
			status:   http.StatusOK,
			bodyWant: `{"token":"jwt-token"}`,
			setup: func(s *userHandlerServiceMock, _ *userHandlerLoggerMock) {
				s.On("Login", "alice", "secret").Return(model.UserLoginResponse{Token: "jwt-token"}, nil).Once()
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, logger := new(userHandlerServiceMock), new(userHandlerLoggerMock)
			tc.setup(s, logger)
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/users/login", strings.NewReader(tc.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			NewUserHandler(s, logger, utils.NewRequestUtils(config.Config{}, cfg), utils.NewResponseUtils(cfg), config.Config{}).LoginUser(ctx)
			require.Equal(t, tc.status, rec.Code)
			require.JSONEq(t, tc.bodyWant, rec.Body.String())
			s.AssertExpectations(t)
			logger.AssertExpectations(t)
		})
	}
}

func TestUserHandler_GetSelfInfo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfgErr := config.ConfigError{
		ErrorTitle:             "Error",
		ErrorAuthHeaderMissing: "Authorization header is missing",
		ErrorJWTInvalid:        "Invalid JWT token",
		ErrorUserNotFound:      "User not found",
	}
	cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub"}
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	tests := []struct {
		name     string
		claims   any
		setClaim bool
		setup    func(*userHandlerServiceMock, *userHandlerLoggerMock)
		status   int
		bodyWant string
		wantUID  bool
	}{
		{
			name:     "claims missing",
			status:   http.StatusUnauthorized,
			bodyWant: `{"error_title":"Error","message":"Authorization header is missing"}`,
		},
		{
			name: "claims wrong type", setClaim: true, claims: "not-claims",
			status:   http.StatusUnauthorized,
			bodyWant: `{"error_title":"Error","message":"Invalid JWT token"}`,
		},
		{
			name: "user id not uuid", setClaim: true, claims: jwt.MapClaims{"sub": "not-a-uuid"},
			status:   http.StatusUnauthorized,
			bodyWant: `{"error_title":"Error","message":"Invalid JWT token"}`,
		},
		{
			name: "user id wrong type", setClaim: true, claims: jwt.MapClaims{"sub": 123},
			status:   http.StatusUnauthorized,
			bodyWant: `{"error_title":"Error","message":"Invalid JWT token"}`,
		},
		{
			name: "user id uuid type", setClaim: true, claims: jwt.MapClaims{"sub": userID},
			status: http.StatusOK, wantUID: true,
			setup: func(s *userHandlerServiceMock, _ *userHandlerLoggerMock) {
				s.On("GetUserById", userID).Return(&model.User{BaseDBColumns: model.BaseDBColumns{ID: userID}, Username: "alice"}, nil).Once()
			},
		},
		{
			name: "service error", setClaim: true, claims: jwt.MapClaims{"sub": userID.String()},
			status:   http.StatusUnauthorized,
			bodyWant: `{"error_title":"Error","message":"Invalid JWT token"}`,
			setup: func(s *userHandlerServiceMock, l *userHandlerLoggerMock) {
				err := errors.New("db failed")
				s.On("GetUserById", userID).Return(nil, err).Once()
				l.On("WriteLogError", err.Error(), mock.Anything).Return().Once()
			},
		},
		{
			name: "user not found", setClaim: true, claims: jwt.MapClaims{"sub": userID.String()},
			status:   http.StatusNotFound,
			bodyWant: `{"error_title":"Error","message":"User not found"}`,
			setup: func(s *userHandlerServiceMock, l *userHandlerLoggerMock) {
				s.On("GetUserById", userID).Return(nil, nil).Once()
				l.On("WriteLogError", "User not found for ID: "+userID.String(), mock.Anything).Return().Once()
			},
		},
		{
			name: "success", setClaim: true, claims: jwt.MapClaims{"sub": userID.String()},
			status:  http.StatusOK,
			wantUID: true,
			setup: func(s *userHandlerServiceMock, _ *userHandlerLoggerMock) {
				s.On("GetUserById", userID).Return(&model.User{BaseDBColumns: model.BaseDBColumns{ID: userID, OrderNo: 7}, Username: "alice", Email: "alice@example.com"}, nil).Once()
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, l := new(userHandlerServiceMock), new(userHandlerLoggerMock)
			if tc.setup != nil {
				tc.setup(s, l)
			} else if tc.status == http.StatusUnauthorized {
				l.On("WriteLogError", mock.Anything, mock.Anything).Return().Once()
			}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
			if tc.setClaim {
				ctx.Set(cfg.ClaimsKey, tc.claims)
			}
			h := NewUserHandler(s, l, utils.NewRequestUtils(cfg, cfgErr), utils.NewResponseUtils(cfgErr), cfg).(*userHandler)
			h.GetSelfInfo(ctx)
			require.Equal(t, tc.status, rec.Code)
			if tc.bodyWant != "" {
				require.JSONEq(t, tc.bodyWant, rec.Body.String())
			}
			if tc.wantUID {
				got, ok := ctx.Get(cfg.UserIDKey)
				require.True(t, ok)
				require.Equal(t, userID, got)
				require.Contains(t, rec.Body.String(), `"username":"alice"`)
			} else {
				_, ok := ctx.Get(cfg.UserIDKey)
				require.False(t, ok)
			}
			s.AssertExpectations(t)
			l.AssertExpectations(t)
		})
	}
}
