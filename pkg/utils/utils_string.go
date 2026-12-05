package utils

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"golang.org/x/crypto/bcrypt"
)

type StringUtils interface {
	GenerateRandomString(length int) (string, error)
	HashString(stringValue string) (string, error)
	IsEqualsHash(stringValue string, hashValue string) (bool, error)
}

type stringUtils struct {
	cfg      config.Config
	cfgError config.ConfigError
	logger   LoggerUtils
}

func NewStringUtils(cfg config.Config, cfgError config.ConfigError, logger LoggerUtils) StringUtils {
	return &stringUtils{
		cfg:      cfg,
		cfgError: cfgError,
		logger:   logger,
	}
}

func (self *stringUtils) GenerateRandomString(length int) (string, error) {
	if length <= 0 {
		self.logger.WriteLogError(self.cfgError.ErrorLengthZero)
		return self.cfg.StringEmpty, errors.New(self.cfgError.ErrorLengthZero)
	}

	result := strings.ReplaceAll(uuid.New().String(), self.cfg.Dash, self.cfg.StringEmpty)
	pass_len := len(result)

	for pass_len < length {
		result += strings.ReplaceAll(uuid.New().String(), self.cfg.Dash, self.cfg.StringEmpty)
		pass_len = len(result)
	}

	result = result[:length]
	return result, nil
}

func (self *stringUtils) HashString(stringValue string) (string, error) {
	// Implementation for hashing string
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(stringValue), bcrypt.DefaultCost)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return "", errors.New(self.cfgError.ErrorHashFailed)
	}
	return string(hashBytes), nil
}

func (self *stringUtils) IsEqualsHash(stringValue string, hashValue string) (bool, error) {
	// Implementation for comparing hashed strings
	err := bcrypt.CompareHashAndPassword([]byte(hashValue), []byte(stringValue))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			self.logger.WriteLogError(err.Error())
			return false, nil
		}
		self.logger.WriteLogError(err.Error())
		return false, errors.New(self.cfgError.ErrorHashFailed)
	}
	return true, nil
}
