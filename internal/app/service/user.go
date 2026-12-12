package service

import (
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	config "github.com/pvlearning002/ebvn_assignment/internal/config"
	utils "github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type User interface {
	CreateUser(user *model.User) (*model.User, error)
	Login(username, password string) (*model.User, error)
}

type userService struct {
	userRepo    repo_user.UserRepository
	stringUtils utils.StringUtils
	cfg         config.Config
	logger      utils.LoggerUtils
}

func NewUserService(userRepo repo_user.UserRepository,
	stringUtils utils.StringUtils,
	cfg config.Config,
	logger utils.LoggerUtils) User {
	return &userService{userRepo: userRepo, stringUtils: stringUtils, cfg: cfg, logger: logger}
}

func (self *userService) CreateUser(user *model.User) (*model.User, error) {
	createdUser, err := self.userRepo.CreateUser(user)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	return createdUser, nil
}

func (self *userService) Login(username, password string) (*model.User, error) {
	user, err := self.userRepo.Login(username, password)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	return user, nil
}
