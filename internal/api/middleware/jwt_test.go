package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type jwtValidatorMock struct{ mock.Mock }

func (m *jwtValidatorMock) ValidateJWT(token string) (jwt.MapClaims, error) {
	a := m.Called(token)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(jwt.MapClaims), a.Error(1)
}

func TestJWTAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{AuthorizationHeader: "Authorization", StringEmpty: "", StringSpace: " ", AuthHeaderPrefix: "Bearer", ClaimsKey: "claims"}
	response := utils.NewResponseUtils(config.ConfigError{ErrorTitle: "Error", ErrorAuthHeaderMissing: "missing", ErrorInvalidTokenFormat: "bad format", ErrorJWTInvalid: "invalid token"})
	tests := []struct {
		name, header string
		setup        func(*jwtValidatorMock)
		status       int
		wantNext     bool
	}{
		{name: "missing header", status: http.StatusUnauthorized},
		{name: "bad format", header: "Basic token", status: http.StatusUnauthorized},
		{name: "validator error", header: "Bearer bad", status: http.StatusUnauthorized, setup: func(v *jwtValidatorMock) { v.On("ValidateJWT", "bad").Return(nil, errors.New("invalid")).Once() }},
		{name: "success", header: "bEaReR good", status: http.StatusOK, wantNext: true, setup: func(v *jwtValidatorMock) { v.On("ValidateJWT", "good").Return(jwt.MapClaims{"sub": "1"}, nil).Once() }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			validator := new(jwtValidatorMock)
			if tc.setup != nil {
				tc.setup(validator)
			}
			rec := httptest.NewRecorder()
			ctx, engine := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				ctx.Request.Header.Set("Authorization", tc.header)
			}
			next := false
			engine.GET("/", NewJwtAuth(validator, response, cfg).JWTAuthMiddleware(), func(c *gin.Context) { next = true })
			engine.ServeHTTP(rec, ctx.Request)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, tc.wantNext, next)
			validator.AssertExpectations(t)
		})
	}
}
