package model

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/require"
)

type userLoginResponseJWTGeneratorMock struct {
	err error
}

func (m userLoginResponseJWTGeneratorMock) GenerateJWT(jwt.MapClaims) (string, error) {
	return "", m.err
}

func TestGetUserLoginResponse(t *testing.T) {
	t.Run("generates token with user claims", func(t *testing.T) {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, err)

		privateKeyPath := filepath.Join(t.TempDir(), "private.pem")
		privateKeyPEM := pem.EncodeToMemory(&pem.Block{
			Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key),
		})
		require.NoError(t, os.WriteFile(privateKeyPath, privateKeyPEM, 0600))
		t.Setenv("CONFIG_PRIVATE_KEY_PATH", privateKeyPath)
		t.Setenv("CONFIG_TOKEN_EXPIRATION_HOURS", "2")

		before := time.Now()
		got, err := GetUserLoginResponse(&User{
			BaseDBColumns: BaseDBColumns{
				ID:      uuid.MustParse("00000000-0000-0000-0000-000000000001"),
				OrderNo: 42,
			},
			Username: "alice", FName: "Alice", LName: "Smith",
		})
		after := time.Now()
		require.NoError(t, err)
		require.NotEmpty(t, got.Token)

		parsed, err := jwt.Parse(got.Token, func(token *jwt.Token) (interface{}, error) {
			require.Equal(t, jwt.SigningMethodRS256.Alg(), token.Method.Alg())
			return &key.PublicKey, nil
		})
		require.NoError(t, err)
		require.True(t, parsed.Valid)
		claims, ok := parsed.Claims.(jwt.MapClaims)
		require.True(t, ok)
		require.Equal(t, "00000000-0000-0000-0000-000000000001", claims["sub"])
		require.Equal(t, float64(42), claims["order"])
		require.Equal(t, "alice", claims["username"])
		require.Equal(t, "Alice Smith", claims["fullname"])

		iat, err := claims.GetIssuedAt()
		require.NoError(t, err)
		require.NotNil(t, iat)
		require.False(t, iat.Time.Before(before.Add(-time.Second)))
		require.False(t, iat.Time.After(after.Add(time.Second)))

		exp, err := claims.GetExpirationTime()
		require.NoError(t, err)
		require.NotNil(t, exp)
		require.InDelta(t, 2*time.Hour.Seconds(), exp.Time.Sub(iat.Time).Seconds(), 1)
	})

	t.Run("returns error when private key cannot be loaded", func(t *testing.T) {
		t.Setenv("CONFIG_PRIVATE_KEY_PATH", filepath.Join(t.TempDir(), "missing.pem"))

		got, err := GetUserLoginResponse(&User{Username: "alice"})
		require.Error(t, err)
		require.Equal(t, UserLoginResponse{}, got)
	})

	t.Run("returns error when token generation fails", func(t *testing.T) {
		wantErr := errors.New("signing failed")
		previousFactory := newJwtGeneratorUtilsDefault
		newJwtGeneratorUtilsDefault = func() (utils.JwtGeneratorUtils, error) {
			return userLoginResponseJWTGeneratorMock{err: wantErr}, nil
		}
		t.Cleanup(func() { newJwtGeneratorUtilsDefault = previousFactory })

		got, err := GetUserLoginResponse(&User{Username: "alice"})
		require.ErrorIs(t, err, wantErr)
		require.Equal(t, UserLoginResponse{}, got)
	})
}
