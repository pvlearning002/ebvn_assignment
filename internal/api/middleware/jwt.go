package middleware

import (
	gin "github.com/gin-gonic/gin"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type JwtAuth interface {
	JWTAuthMiddleware() gin.HandlerFunc
}

type jwtAuth struct {
	jwtValidator utils.JwtValidatorUtils
}

func NewJwtAuth(jwtValidator utils.JwtValidatorUtils) JwtAuth {
	return &jwtAuth{
		jwtValidator: jwtValidator,
	}
}

func (self *jwtAuth) JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the JWT token from the Authorization header
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Authorization header is missing"})
			return
		}
		// Validate the JWT token
		claims, err := self.jwtValidator.ValidateJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token"})
			return
		}
		// Store the claims in the context for further use
		c.Set("claims", claims)
		c.Next()
	}
}
