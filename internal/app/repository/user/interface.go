package repository_user

import (
	"github.com/google/uuid"
	model "github.com/pvlearning002/ebvn_assignment/internal/app/model"
)

type UserRepository interface {
	CreateUser(user *model.User, execUser ...int) (*model.User, error)
	GetUserByID(id uuid.UUID) (*model.User, error)
	GetUserByOrderNo(orderNo int) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	UpdateUser(user *model.User, execUser ...int) error
	ChangePassword(id uuid.UUID, newPassword string, execUser ...int) error
	DeleteUser(id uuid.UUID, execUser ...int) error
	DeleteUserHard(id uuid.UUID, execUser ...int) error
	Login(username string, password string) (*model.User, error)
	InitAdminUser() (*model.User, error)
}
