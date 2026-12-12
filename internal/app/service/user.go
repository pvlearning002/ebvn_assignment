package service

import (
	"errors"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	config "github.com/pvlearning002/ebvn_assignment/internal/config"
	utils "github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type User interface {
	CreateUser(user *model.User) (*model.User, error)
	Login(username, password string) (string, error)
}

type userService struct {
	userRepo     repo_user.UserRepository
	stringUtils  utils.StringUtils
	cfg          config.Config
	logger       utils.LoggerUtils
	jwtGenerator utils.JwtGeneratorUtils
}

func NewUserService(userRepo repo_user.UserRepository,
	stringUtils utils.StringUtils,
	cfg config.Config,
	logger utils.LoggerUtils,
	jwtGenerator utils.JwtGeneratorUtils) User {
	return &userService{userRepo: userRepo, stringUtils: stringUtils, cfg: cfg, logger: logger, jwtGenerator: jwtGenerator}
}

func (self *userService) CreateUser(user *model.User) (*model.User, error) {
	createdUser, err := self.userRepo.CreateUser(user)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	return createdUser, nil
}

func (self *userService) Login(username, password string) (string, error) {
	user, err := self.userRepo.Login(username, password)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return "", err
	}
	if user == nil {
		return "", errors.New("invalid username or password")
	}
	tokenInfo := jwt.MapClaims{
		"sub":  user.OrderNo,
		"name": user.FName + " " + user.LName,
		"iat":  jwt.NewNumericDate(time.Now()),
		"exp":  jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // Expires in 24 hours
	}
	tokenString, err := self.jwtGenerator.GenerateJWT(tokenInfo)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return "", err
	}
	return tokenString, nil
}
