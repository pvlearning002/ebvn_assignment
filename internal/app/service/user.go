package service

import (
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
)

type UserService interface {
	CreateUser(user *model.User) (*model.User, error)
}

type userService struct {
	userRepo repo_user.UserRepository
}

func NewUserService(userRepo repo_user.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (self *userService) CreateUser(user *model.User) (*model.User, error) {
	if err := self.userRepo.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}
