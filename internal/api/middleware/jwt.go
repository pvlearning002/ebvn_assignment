package middleware

import (
	"net/http"
	"strings"

	gin "github.com/gin-gonic/gin"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type JwtAuth interface {
	JWTAuthMiddleware() gin.HandlerFunc
}

type jwtAuth struct {
	jwtValidator utils.JwtValidatorUtils
	response     utils.ResponseUtils
	cfg          config.Config
}

func NewJwtAuth(jwtValidator utils.JwtValidatorUtils, response utils.ResponseUtils, cfg config.Config) JwtAuth {
	return &jwtAuth{
		jwtValidator: jwtValidator,
		response:     response,
		cfg:          cfg,
	}
}

func (self *jwtAuth) JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the JWT token from the Authorization header
		authHeader := c.GetHeader(self.cfg.AuthorizationHeader)
		if authHeader == self.cfg.StringEmpty {
			c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorAuthHeaderMissing())
			return
		}
		authHeaderParts := strings.SplitN(authHeader, self.cfg.StringSpace, 2)
		if len(authHeaderParts) >= 2 && strings.EqualFold(authHeaderParts[0], self.cfg.AuthHeaderPrefix) {
			authHeader = authHeaderParts[1]
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorInvalidTokenFormat())
			return
		}
		tokenString := authHeaderParts[1]

		// Validate the JWT token
		claims, err := self.jwtValidator.ValidateJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
			return
		}
		// Store the claims in the context for further use
		c.Set(self.cfg.ClaimsKey, claims)
		c.Next()
	}
}
