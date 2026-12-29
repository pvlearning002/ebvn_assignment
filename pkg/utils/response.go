package utils

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
)

type ResponseMessage struct {
	Title   string `json:"error_title"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

type ResponseUtils interface {
	GetInputFieldError(err error) ResponseMessage
	GetErrorInternalServer() ResponseMessage
	GetErrorInvalidInput() ResponseMessage
	GetErrorUrlNotFound() ResponseMessage
	GetErrorDB(err error) (responseCode int, response ResponseMessage)
	GetErrorAuthHeaderMissing() ResponseMessage
	GetErrorJWTInvalid() ResponseMessage
	GetErrorLoginFailed() (responseCode int, response ResponseMessage)
	GetErrorInvalidTokenFormat() ResponseMessage
	GetErrorUserNotFound() ResponseMessage
}

type responseUtils struct {
	cfgError config.ConfigError
}

func NewResponseUtils(cfgError config.ConfigError) ResponseUtils {
	return &responseUtils{
		cfgError: cfgError,
	}
}

func (self *responseUtils) GetInputFieldError(err error) ResponseMessage {
	if is_ok := errors.As(err, &validator.ValidationErrors{}); !is_ok {
		return self.GetErrorInvalidInput()
	}
	var errs []string
	for _, err := range err.(validator.ValidationErrors) {
		errs = append(errs, err.Field()+" is invalid ("+err.Tag()+")")
	}
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorInvalidInput,
		Details: errs,
	}
}

func (self *responseUtils) GetErrorInternalServer() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorInternalServer,
	}
}

func (self *responseUtils) GetErrorInvalidInput() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorInvalidInput,
	}
}

func (self *responseUtils) GetErrorUrlNotFound() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorUrlNotFound,
	}
}

func (self *responseUtils) GetErrorAuthHeaderMissing() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorAuthHeaderMissing,
	}
}

func (self *responseUtils) GetErrorInvalidTokenFormat() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorInvalidTokenFormat,
	}
}

func (self *responseUtils) GetErrorUserNotFound() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorUserNotFound,
	}
}

func (self *responseUtils) GetErrorJWTInvalid() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorJWTInvalid,
	}
}

func (self *responseUtils) GetErrorHashFailed() ResponseMessage {
	return ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorHashFailed,
	}
}

func (self *responseUtils) GetErrorLoginFailed() (responseCode int, response ResponseMessage) {
	return http.StatusUnauthorized, ResponseMessage{
		Title:   self.cfgError.ErrorTitle,
		Message: self.cfgError.ErrorInvalidUsernameOrPassword,
	}
}

func (self *responseUtils) GetErrorDB(err error) (responseCode int, response ResponseMessage) {
	errText := strings.ToLower(err.Error())
	responseCode = http.StatusInternalServerError
	errMsg := self.cfgError.ErrorDBNotDefined

	switch {
	case self.cfgError.ErrorDBUsernameExists != "" && strings.Contains(errText, strings.ToLower(self.cfgError.ErrorDBUsernameExists)):
		responseCode = http.StatusConflict
		errMsg = self.cfgError.ErrorDBUsernameExists
	case self.cfgError.ErrorDBEmailExists != "" && strings.Contains(errText, strings.ToLower(self.cfgError.ErrorDBEmailExists)):
		responseCode = http.StatusConflict
		errMsg = self.cfgError.ErrorDBEmailExists
	case self.cfgError.ErrorDBDuplicateKeyValue != "" && strings.Contains(errText, strings.ToLower(self.cfgError.ErrorDBDuplicateKeyValue)) && strings.Contains(errText, strings.ToLower(self.cfgError.ErrorDBBookmarksUserIdUrlKey)):
		responseCode = http.StatusConflict
		errMsg = self.cfgError.ErrorDBMsgDuplicateKeyValueBookmark
	case self.cfgError.ErrorDBRecordNotFound != "" && strings.Contains(errText, strings.ToLower(self.cfgError.ErrorDBRecordNotFound)):
		responseCode = http.StatusNotFound
		errMsg = self.cfgError.ErrorDBRecordNotFound
	}

	return responseCode, ResponseMessage{
		Title:   self.cfgError.ErrorDBTitle,
		Message: errMsg,
	}
}
