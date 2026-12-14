package model

import (
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	config "github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type UserLoginResponse struct {
	Token string `json:"token"`
}

var newJwtGeneratorUtilsDefault = utils.NewJwtGeneratorUtilsDefault

func GetUserLoginResponse(user *User) (UserLoginResponse, error) {
	jwtGenerator, err := newJwtGeneratorUtilsDefault()
	logger := utils.NewLoggerUtils()
	if err != nil {
		return UserLoginResponse{}, err
	}
	tokenInfo := jwt.MapClaims{
		"sub":      user.ID,
		"order":    user.OrderNo,
		"username": user.Username,
		"fullname": user.FName + " " + user.LName,
		"iat":      jwt.NewNumericDate(time.Now()),
		"exp":      jwt.NewNumericDate(time.Now().Add(time.Duration(config.CreateNewConfig().TokenExpirationHours) * time.Hour)), // Expires in 24 hours
	}
	tokenString, err := jwtGenerator.GenerateJWT(tokenInfo)
	if err != nil {
		logger.WriteLogError(err.Error())
		return UserLoginResponse{}, err
	}
	return UserLoginResponse{Token: tokenString}, nil
}
