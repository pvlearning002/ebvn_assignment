package repo_user

import (
	"uuid"

	model "github.com/pvlearning002/ebvn_assignment/internal/app/model"
)

type UserRepository interface {
	CreateUser(user *model.User) error
	GetUserByID(id uuid.UUID) (*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUser(id uuid.UUID) error
}
