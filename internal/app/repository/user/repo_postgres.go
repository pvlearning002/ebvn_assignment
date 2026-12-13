package repository_user

import (
	"errors"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	gorm "gorm.io/gorm"
)

type UserRepositoryPostgresImpl struct {
	db          *gorm.DB
	logger      utils.LoggerUtils
	stringUtils utils.StringUtils
	configError *config.ConfigError
}

func NewUserRepositoryPostgres(db *gorm.DB, logger utils.LoggerUtils, stringUtils utils.StringUtils, configError *config.ConfigError) UserRepository {
	return &UserRepositoryPostgresImpl{db: db, logger: logger, stringUtils: stringUtils, configError: configError}
}

func (self *UserRepositoryPostgresImpl) hashPassword(user *model.User) (string, error) {
	result := ""
	if user.Password != "" {
		pwd, err := self.stringUtils.HashString(user.Password)
		if err != nil {
			return result, err
		}
		result = pwd
	}
	return result, nil
}

func (self *UserRepositoryPostgresImpl) CreateUser(user *model.User, execUser ...int) (*model.User, error) {
	pwd, err := self.hashPassword(user)
	if err != nil {
		return nil, err
	}
	user.Password = pwd
	user.SetTraceInfoInserted(execUser...)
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

func (self *UserRepositoryPostgresImpl) UpdateUser(user *model.User, execUser ...int) error {
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Save(user).Error
}

func (self *UserRepositoryPostgresImpl) ChangePassword(id uuid.UUID, newPassword string, execUser ...int) error {
	var user model.User
	if err := self.db.Where("id = ?", id).First(&user).Error; err != nil {
		return err
	}
	pwd, err := self.hashPassword(&model.User{Password: newPassword})
	if err != nil {
		return err
	}
	user.Password = pwd
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Save(&user).Error
}

func (self *UserRepositoryPostgresImpl) DeleteUser(id uuid.UUID, execUser ...int) error {
	var user model.User
	if err := self.db.Where("id = ?", id).First(&user).Error; err != nil {
		return err
	}
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Delete(&user).Error
}

func (self *UserRepositoryPostgresImpl) DeleteUserSoft(id uuid.UUID, execUser ...int) error {
	var user model.User
	if err := self.db.Where("id = ?", id).First(&user).Error; err != nil {
		return err
	}
	user.IsDeleted = true
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Save(&user).Error
}

func (self *UserRepositoryPostgresImpl) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := self.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (self *UserRepositoryPostgresImpl) Login(username, password string) (*model.User, error) {
	var user model.User
	if err := self.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	matches, err := self.stringUtils.IsEqualsHash(password, user.Password)
	if err != nil {
		return nil, err
	}
	if !matches {
		return nil, errors.New(self.configError.ErrorWrongPassword)
	}

	return &user, nil
}
