package repository_user

import (
	"errors"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"gorm.io/gorm"
)

type UserRepositoryPostgresImpl struct {
	db          *gorm.DB
	postgresDB  utils.PostgresClientUtils
	logger      *utils.LoggerUtils
	stringUtils utils.StringUtils
	configError *config.ConfigError
}

func NewUserRepositoryPostgres(postgresDB utils.PostgresClientUtils, logger *utils.LoggerUtils, stringUtils utils.StringUtils, configError *config.ConfigError) UserRepository {
	db, _ := postgresDB.GetDB()
	return &UserRepositoryPostgresImpl{
		db:          db,
		postgresDB:  postgresDB,
		logger:      logger,
		stringUtils: stringUtils,
		configError: configError,
	}
}

func (self *UserRepositoryPostgresImpl) hashPassword(user *model.User) (string, error) {
	if user.Password == "" {
		return "", nil
	}
	return self.stringUtils.HashString(user.Password)
}

func (self *UserRepositoryPostgresImpl) CreateUser(user *model.User, execUser ...int) (*model.User, error) {
	password, err := self.hashPassword(user)
	if err != nil {
		return nil, err
	}
	user.Password = password
	user.SetTraceInfoInserted(execUser...)
	if err := self.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func (self *UserRepositoryPostgresImpl) GetUserByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	if err := self.db.Where("id = ? AND is_deleted = ?", id, false).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (self *UserRepositoryPostgresImpl) GetUserByOrderNo(orderNo int) (*model.User, error) {
	var user model.User
	if err := self.db.Where("order_no = ? AND is_deleted = ?", orderNo, false).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (self *UserRepositoryPostgresImpl) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := self.db.Where("username = ? AND is_deleted = ?", username, false).First(&user).Error; err != nil {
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
	password, err := self.hashPassword(&model.User{Password: newPassword})
	if err != nil {
		return err
	}
	user.Password = password
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Save(&user).Error
}

func (self *UserRepositoryPostgresImpl) DeleteUser(id uuid.UUID, execUser ...int) error {
	var user model.User
	if err := self.db.Where("id = ?", id).First(&user).Error; err != nil {
		return err
	}
	user.IsDeleted = true
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Save(&user).Error
}

func (self *UserRepositoryPostgresImpl) DeleteUserHard(id uuid.UUID, execUser ...int) error {
	var user model.User
	if err := self.db.Where("id = ?", id).First(&user).Error; err != nil {
		return err
	}
	user.SetTraceInfoUpdated(execUser...)
	return self.db.Delete(&user).Error
}

func (self *UserRepositoryPostgresImpl) Login(username, password string) (*model.User, error) {
	var user model.User
	if err := self.db.Where("username = ? AND is_deleted = ?", username, false).First(&user).Error; err != nil {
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

func (self *UserRepositoryPostgresImpl) InitAdminUser() (*model.User, error) {
	db, err := self.postgresDB.GetDB()
	if err != nil {
		return nil, err
	}
	self.db = db

	cfgPostgres := self.postgresDB.GetConfigDB()
	adminUser, err := self.GetUserByUsername(cfgPostgres.AdminUsername)
	if err != nil {
		adminUser = &model.User{
			Username: cfgPostgres.AdminUsername,
			Password: cfgPostgres.AdminPassword,
			Email:    cfgPostgres.AdminEmail,
			FName:    cfgPostgres.AdminFirstname,
			MName:    cfgPostgres.AdminMiddlename,
			LName:    cfgPostgres.AdminLastname,
		}
		return self.CreateUser(adminUser)
	} else {
		password, err := self.hashPassword(&model.User{Password: cfgPostgres.AdminPassword})
		if err != nil {
			return nil, err
		}
		adminUser.Password = password
		if err := self.UpdateUser(adminUser); err != nil {
			return nil, err
		}
		return adminUser, nil
	}
}
