package repository_user

import (
	"uuid"

	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	gorm "gorm.io/gorm"
)

type UserRepositoryPostgresImpl struct {
	db *gorm.DB
}

func NewUserRepositoryPostgres(db *gorm.DB) UserRepository {
	return &UserRepositoryPostgresImpl{db: db}
}

func (self *UserRepositoryPostgresImpl) CreateUser(user *model.User) (*model.User, error) {
	if err := self.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (self *UserRepositoryPostgresImpl) GetUserByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	err := self.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (self *UserRepositoryPostgresImpl) UpdateUser(user *model.User) error {
	return self.db.Save(user).Error
}

func (self *UserRepositoryPostgresImpl) DeleteUser(id uuid.UUID) error {
	return self.db.Delete(&model.User{}, "id = ?", id).Error
}

func (self *UserRepositoryPostgresImpl) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := self.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (self *UserRepositoryPostgresImpl) Login(username string, password string) (*model.User, error) {

	var user model.User
	err := self.db.Where("username = ? AND password = ?", username, password).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
