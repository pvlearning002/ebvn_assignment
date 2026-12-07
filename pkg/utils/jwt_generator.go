package utils

import (
	"crypto/rsa"
	os "os"

	"github.com/golang-jwt/jwt/v5"
)

type JwtGeneratorUtils interface {
	GenerateJWT(jwtContent jwt.MapClaims) (string, error)
}

type jwtGeneratorUtils struct {
	privateKey *rsa.PrivateKey
}

func NewJwtGeneratorUtils(privateKeyPath string) (JwtGeneratorUtils, error) {
	// Implementation for loading private key from path
	logger := NewLoggerUtils()
	privateKeyData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		logger.WriteLogError("Error reading private key file: " + err.Error())
		return nil, err
	}
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyData)
	if err != nil {
		logger.WriteLogError("Error parsing private key: " + err.Error())
		return nil, err
	}
	return &jwtGeneratorUtils{
		privateKey: privateKey,
	}, nil
}

func (self *jwtGeneratorUtils) GenerateJWT(jwtContent jwt.MapClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwtContent)
	return token.SignedString(self.privateKey)
}
