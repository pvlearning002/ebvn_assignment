package service

import (
	"errors"

	"github.com/google/uuid"

	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	config "github.com/pvlearning002/ebvn_assignment/internal/config"
	utils "github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type User interface {
	CreateUser(user *model.User, execUser ...int) (*model.User, error)
	Login(username, password string) (model.UserLoginResponse, error)
	GetUserById(id uuid.UUID) (*model.User, error)
}

type userService struct {
	userRepo     repo_user.UserRepository
	stringUtils  utils.StringUtils
	cfg          config.Config
	logger       utils.LoggerUtils
	jwtGenerator utils.JwtGeneratorUtils
	cfgErr       config.ConfigError
}

func NewUserService(userRepo repo_user.UserRepository,
	stringUtils utils.StringUtils,
	cfg config.Config,
	logger utils.LoggerUtils,
	jwtGenerator utils.JwtGeneratorUtils,
	cfgErr config.ConfigError) User {
	return &userService{userRepo: userRepo, stringUtils: stringUtils, cfg: cfg, logger: logger, jwtGenerator: jwtGenerator, cfgErr: cfgErr}
}

func (self *userService) CreateUser(user *model.User, execUser ...int) (*model.User, error) {
	createdUser, err := self.userRepo.CreateUser(user, execUser...)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	return createdUser, nil
}

func (self *userService) Login(username, password string) (model.UserLoginResponse, error) {
	user, err := self.userRepo.Login(username, password)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return model.UserLoginResponse{}, err
	}
	if user == nil {
		self.logger.WriteLogError(self.cfgErr.ErrorInvalidUsernameOrPassword)
		return model.UserLoginResponse{}, errors.New(self.cfgErr.ErrorInvalidUsernameOrPassword)
	}
	return model.GetUserLoginResponse(user)
}

func (self *userService) GetUserById(id uuid.UUID) (*model.User, error) {
	user, err := self.userRepo.GetUserByID(id)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	if user == nil {
		self.logger.WriteLogError(self.cfgErr.ErrorUserNotFound)
		return nil, errors.New(self.cfgErr.ErrorUserNotFound)
	}
	return user, nil
}
