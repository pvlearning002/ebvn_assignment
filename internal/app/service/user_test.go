package service

import (
	"errors"
	"testing"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type userServiceRepoMock struct{ mock.Mock }

func (m *userServiceRepoMock) CreateUser(u *model.User) (*model.User, error) {
	a := m.Called(u)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}
func (m *userServiceRepoMock) GetUserByID(id uuid.UUID) (*model.User, error) {
	a := m.Called(id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}
func (m *userServiceRepoMock) UpdateUser(u *model.User) error { return m.Called(u).Error(0) }
func (m *userServiceRepoMock) DeleteUser(id uuid.UUID) error  { return m.Called(id).Error(0) }
func (m *userServiceRepoMock) GetUserByUsername(username string) (*model.User, error) {
	a := m.Called(username)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}
func (m *userServiceRepoMock) Login(username, password string) (*model.User, error) {
	a := m.Called(username, password)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}

type userServiceStringMock struct{ mock.Mock }

func (m *userServiceStringMock) HashString(s string) (string, error) {
	a := m.Called(s)
	return a.String(0), a.Error(1)
}
func (m *userServiceStringMock) GenerateRandomString(n int) (string, error) {
	a := m.Called(n)
	return a.String(0), a.Error(1)
}
func (m *userServiceStringMock) IsEqualsHash(s, h string) (bool, error) {
	a := m.Called(s, h)
	return a.Bool(0), a.Error(1)
}

type userServiceLoggerMock struct{ mock.Mock }

type userServiceJWTMock struct{ mock.Mock }

func (m *userServiceJWTMock) GenerateJWT(claims jwt.MapClaims) (string, error) {
	a := m.Called(claims)
	return a.String(0), a.Error(1)
}

func (m *userServiceLoggerMock) SetLogLevel(s string)               { m.Called(s) }
func (m *userServiceLoggerMock) GetPathFunction(skip ...int) string { return m.Called(skip).String(0) }
func (m *userServiceLoggerMock) BuildLogMessage(s string, skip ...int) string {
	return m.Called(s, skip).String(0)
}
func (m *userServiceLoggerMock) WriteLogInfo(s string, skip ...int)    { m.Called(s, skip) }
func (m *userServiceLoggerMock) WriteLogError(s string, skip ...int)   { m.Called(s, skip) }
func (m *userServiceLoggerMock) WriteLogDebug(s string, skip ...int)   { m.Called(s, skip) }
func (m *userServiceLoggerMock) WriteLogWarning(s string, skip ...int) { m.Called(s, skip) }

var _ repo_user.UserRepository = (*userServiceRepoMock)(nil)
var _ utils.StringUtils = (*userServiceStringMock)(nil)
var _ utils.LoggerUtils = (*userServiceLoggerMock)(nil)
var _ utils.JwtGeneratorUtils = (*userServiceJWTMock)(nil)

func TestNewUserService(t *testing.T) {
	got := NewUserService(new(userServiceRepoMock), new(userServiceStringMock), config.Config{}, new(userServiceLoggerMock), new(userServiceJWTMock))
	require.NotNil(t, got)
	require.IsType(t, &userService{}, got)
}

func TestUserService_CreateUser(t *testing.T) {
	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("insert failed")
		u := &model.User{Username: "alice", Password: "plain"}
		hasher, repo, logger := new(userServiceStringMock), new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("CreateUser", u).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()
		got, err := NewUserService(repo, hasher, config.Config{}, logger, new(userServiceJWTMock)).CreateUser(u)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		require.Equal(t, "plain", u.Password)
	})
	t.Run("success", func(t *testing.T) {
		u := &model.User{Username: "alice", Password: "plain"}
		hasher, repo := new(userServiceStringMock), new(userServiceRepoMock)
		repo.On("CreateUser", u).Return(u, nil).Once()
		got, err := NewUserService(repo, hasher, config.Config{}, new(userServiceLoggerMock), new(userServiceJWTMock)).CreateUser(u)
		require.NoError(t, err)
		require.Same(t, u, got)
		require.Equal(t, "plain", got.Password)
	})
}

func TestUserService_Login(t *testing.T) {
	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("login failed")
		repo, logger := new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("Login", "alice", "secret").Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()
		got, err := NewUserService(repo, new(userServiceStringMock), config.Config{}, logger, new(userServiceJWTMock)).Login("alice", "secret")
		require.Empty(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
	t.Run("success", func(t *testing.T) {
		want := &model.User{OrderNo: 123, FName: "Alice", LName: "Smith"}
		repo, jwtGenerator := new(userServiceRepoMock), new(userServiceJWTMock)
		repo.On("Login", "alice", "secret").Return(want, nil).Once()
		jwtGenerator.On("GenerateJWT", mock.MatchedBy(func(claims jwt.MapClaims) bool {
			return claims["sub"] == 123 && claims["name"] == "Alice Smith" && claims["iat"] != nil && claims["exp"] != nil
		})).Return("signed-token", nil).Once()
		got, err := NewUserService(repo, new(userServiceStringMock), config.Config{}, new(userServiceLoggerMock), jwtGenerator).Login("alice", "secret")
		require.NoError(t, err)
		require.Equal(t, "signed-token", got)
		repo.AssertExpectations(t)
		jwtGenerator.AssertExpectations(t)
	})
	t.Run("nil user", func(t *testing.T) {
		repo := new(userServiceRepoMock)
		repo.On("Login", "alice", "secret").Return(nil, nil).Once()
		got, err := NewUserService(repo, new(userServiceStringMock), config.Config{}, new(userServiceLoggerMock), new(userServiceJWTMock)).Login("alice", "secret")
		require.Empty(t, got)
		require.EqualError(t, err, "invalid username or password")
		repo.AssertExpectations(t)
	})
	t.Run("JWT generation error", func(t *testing.T) {
		wantErr := errors.New("signing failed")
		user := &model.User{OrderNo: 123, FName: "Alice", LName: "Smith"}
		repo, jwtGenerator, logger := new(userServiceRepoMock), new(userServiceJWTMock), new(userServiceLoggerMock)
		repo.On("Login", "alice", "secret").Return(user, nil).Once()
		jwtGenerator.On("GenerateJWT", mock.AnythingOfType("jwt.MapClaims")).Return("", wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()
		got, err := NewUserService(repo, new(userServiceStringMock), config.Config{}, logger, jwtGenerator).Login("alice", "secret")
		require.Empty(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		jwtGenerator.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
}
