package utils

import (
	"crypto/rsa"
	os "os"

	"github.com/golang-jwt/jwt/v5"
)

type JwtValidatorUtils interface {
	ValidateJWT(tokenString string) (jwt.MapClaims, error)
}

type jwtValidatorUtils struct {
	publicKey *rsa.PublicKey
}

func NewJwtValidatorUtils(publicKeyPath string) (JwtValidatorUtils, error) {
	// Implementation for loading public key from path
	logger := NewLoggerUtils()
	publicKeyData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		logger.WriteLogError("Error reading public key file: " + err.Error())
		return nil, err
	}
	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(publicKeyData)
	if err != nil {
		logger.WriteLogError("Error parsing public key: " + err.Error())
		return nil, err
	}
	return &jwtValidatorUtils{
		publicKey: publicKey,
	}, nil
}

func (self *jwtValidatorUtils) ValidateJWT(tokenString string) (jwt.MapClaims, error) {
	logger := NewLoggerUtils()
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return self.publicKey, nil
	})
	if err != nil {
		logger.WriteLogError("Error parsing JWT: " + err.Error())
		return nil, err
	}

	return claims, nil
}
