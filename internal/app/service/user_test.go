package service

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type userServiceRepoMock struct{ mock.Mock }

func (m *userServiceRepoMock) CreateUser(u *model.User, execUser ...int) (*model.User, error) {
	a := m.Called(u, execUser)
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
func (m *userServiceRepoMock) GetUserByOrderNo(orderNo int) (*model.User, error) {
	a := m.Called(orderNo)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.User), a.Error(1)
}
func (m *userServiceRepoMock) UpdateUser(u *model.User, execUser ...int) error {
	return m.Called(u, execUser).Error(0)
}
func (m *userServiceRepoMock) ChangePassword(id uuid.UUID, newPassword string, execUser ...int) error {
	return m.Called(id, newPassword, execUser).Error(0)
}
func (m *userServiceRepoMock) DeleteUserHard(id uuid.UUID, execUser ...int) error {
	return m.Called(id, execUser).Error(0)
}
func (m *userServiceRepoMock) DeleteUser(id uuid.UUID, execUser ...int) error {
	return m.Called(id, execUser).Error(0)
}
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
func (m *userServiceRepoMock) InitAdminUser() (*model.User, error) {
	a := m.Called()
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

func newTestUserService(repo repo_user.UserRepository, logger utils.LoggerUtils, cfgErr config.ConfigError) User {
	return NewUserService(repo, new(userServiceStringMock), config.Config{}, logger, nil, cfgErr)
}

func TestNewUserService(t *testing.T) {
	got := newTestUserService(new(userServiceRepoMock), new(userServiceLoggerMock), config.ConfigError{})
	require.NotNil(t, got)
	require.IsType(t, &userService{}, got)
}

func TestUserService_CreateUser(t *testing.T) {
	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("insert failed")
		u := &model.User{Username: "alice", Password: "plain"}
		repo, logger := new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("CreateUser", u, mock.Anything).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := newTestUserService(repo, logger, config.ConfigError{}).CreateUser(u)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
	t.Run("success", func(t *testing.T) {
		u := &model.User{Username: "alice", Password: "plain"}
		repo := new(userServiceRepoMock)
		// CreateUser should forward an empty executor list unchanged when none is supplied.
		repo.On("CreateUser", u, []int(nil)).Return(u, nil).Once()

		got, err := newTestUserService(repo, new(userServiceLoggerMock), config.ConfigError{}).CreateUser(u)
		require.NoError(t, err)
		require.Same(t, u, got)
		require.Equal(t, "plain", got.Password)
		repo.AssertExpectations(t)
	})
	t.Run("forwards executor user", func(t *testing.T) {
		u := &model.User{Username: "alice"}
		repo := new(userServiceRepoMock)
		repo.On("CreateUser", u, []int{42}).Return(u, nil).Once()

		got, err := newTestUserService(repo, new(userServiceLoggerMock), config.ConfigError{}).CreateUser(u, 42)
		require.NoError(t, err)
		require.Same(t, u, got)
		repo.AssertExpectations(t)
	})
}

func TestUserService_Login(t *testing.T) {
	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("login failed")
		repo, logger := new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("Login", "alice", "secret").Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()

		got, err := newTestUserService(repo, logger, config.ConfigError{}).Login("alice", "secret")
		require.Equal(t, model.UserLoginResponse{}, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
	t.Run("success", func(t *testing.T) {
		privateKeyPath, err := filepath.Abs("../../../private.pem")
		require.NoError(t, err)
		t.Setenv("CONFIG_PRIVATE_KEY_PATH", privateKeyPath)

		repo := new(userServiceRepoMock)
		repo.On("Login", "alice", "secret").Return(&model.User{
			BaseDBColumns: model.BaseDBColumns{OrderNo: 123},
			Username:      "alice", FName: "Alice", LName: "Smith",
		}, nil).Once()

		got, err := newTestUserService(repo, new(userServiceLoggerMock), config.ConfigError{}).Login("alice", "secret")
		require.NoError(t, err)
		require.NotEmpty(t, got.Token)
		repo.AssertExpectations(t)
	})
	t.Run("nil user", func(t *testing.T) {
		const invalidCredentials = "credentials rejected"
		repo, logger := new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("Login", "alice", "secret").Return(nil, nil).Once()
		logger.On("WriteLogError", invalidCredentials, mock.Anything).Return().Once()

		got, err := newTestUserService(repo, logger, config.ConfigError{
			ErrorInvalidUsernameOrPassword: invalidCredentials,
		}).Login("alice", "secret")
		require.Equal(t, model.UserLoginResponse{}, got)
		require.EqualError(t, err, invalidCredentials)
		repo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
}

func TestUserService_GetUserById(t *testing.T) {
	id := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	t.Run("repository error", func(t *testing.T) {
		wantErr := errors.New("lookup failed")
		repo, logger := new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("GetUserByID", id).Return(nil, wantErr).Once()
		logger.On("WriteLogError", wantErr.Error(), mock.Anything).Return().Once()
		got, err := newTestUserService(repo, logger, config.ConfigError{}).GetUserById(id)
		require.Nil(t, got)
		require.ErrorIs(t, err, wantErr)
		repo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
	t.Run("user not found", func(t *testing.T) {
		repo, logger := new(userServiceRepoMock), new(userServiceLoggerMock)
		repo.On("GetUserByID", id).Return(nil, nil).Once()
		logger.On("WriteLogError", "user not found", mock.Anything).Return().Once()
		got, err := newTestUserService(repo, logger, config.ConfigError{ErrorUserNotFound: "user not found"}).GetUserById(id)
		require.Nil(t, got)
		require.EqualError(t, err, "user not found")
		repo.AssertExpectations(t)
		logger.AssertExpectations(t)
	})
	t.Run("success", func(t *testing.T) {
		user := &model.User{BaseDBColumns: model.BaseDBColumns{ID: id}, Username: "alice"}
		repo := new(userServiceRepoMock)
		repo.On("GetUserByID", id).Return(user, nil).Once()
		got, err := newTestUserService(repo, new(userServiceLoggerMock), config.ConfigError{}).GetUserById(id)
		require.NoError(t, err)
		require.Same(t, user, got)
		repo.AssertExpectations(t)
	})
}
