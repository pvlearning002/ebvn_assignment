package utils

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
)

type BindType func(c *gin.Context, obj any) error

type RequestUtils interface {
	BindBody(c *gin.Context, obj any) error
	BindUri(c *gin.Context, obj any) error
	BindQuery(c *gin.Context, obj any) error
	BindHeader(c *gin.Context, obj any) error
	GetUserIdFromRequest(c *gin.Context) (uuid.UUID, error)
	GetUserOrderFromRequest(c *gin.Context) (int, error)
	BindInputFromRequestWithAuth(c *gin.Context, binder BindType) (any, uuid.UUID, error)
}

type requestUtils struct {
	cfg      config.Config
	cfgError config.ConfigError
	response ResponseUtils
}

func NewRequestUtils(cfg config.Config,
	cfgError config.ConfigError) RequestUtils {
	return &requestUtils{
		cfg:      cfg,
		cfgError: cfgError,
		response: NewResponseUtils(cfgError),
	}
}

func (self *requestUtils) BindBody(c *gin.Context, obj any) error {
	return c.ShouldBindJSON(obj)
}

func (self *requestUtils) BindUri(c *gin.Context, obj any) error {
	return c.ShouldBindUri(obj)
}

func (self *requestUtils) BindQuery(c *gin.Context, obj any) error {
	return c.ShouldBindQuery(obj)
}

func (self *requestUtils) BindHeader(c *gin.Context, obj any) error {
	return c.ShouldBindHeader(obj)
}

func (self *requestUtils) GetUserIdFromRequest(c *gin.Context) (uuid.UUID, error) {
	tokenClaims, exists := c.Get(self.cfg.ClaimsKey)
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorAuthHeaderMissing())
		return uuid.Nil, errors.New("authentication claims are missing")
	}
	claims, valid := tokenClaims.(jwt.MapClaims)
	if !valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
		return uuid.Nil, errors.New("invalid JWT claims")
	}
	var id uuid.UUID
	switch claim := claims[self.cfg.UserIDKey].(type) {
	case uuid.UUID:
		id = claim
	case string:
		parsedID, err := uuid.Parse(claim)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
			return uuid.Nil, err
		}
		id = parsedID
	default:
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
		return uuid.Nil, errors.New("invalid Id claim")
	}
	return id, nil
}

func (self *requestUtils) GetUserOrderFromRequest(c *gin.Context) (int, error) {
	tokenClaims, exists := c.Get(self.cfg.ClaimsKey)
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorAuthHeaderMissing())
		return 0, errors.New("authentication claims are missing")
	}
	claims, valid := tokenClaims.(jwt.MapClaims)
	if !valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
		return 0, errors.New("invalid JWT claims")
	}
	var order int
	switch claim := claims[self.cfg.UserOrderKey].(type) {
	case int:
		order = claim
	case string:
		parsedID, err := strconv.Atoi(claim)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
			return 0, err
		}
		order = parsedID
	default:
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
		return 0, errors.New("invalid Id claim")
	}
	return order, nil
}

func (self *requestUtils) BindInputFromRequestWithAuth(c *gin.Context, binder BindType) (any, uuid.UUID, error) {
	if binder == nil {
		return nil, uuid.Nil, errors.New("request binder is nil")
	}
	obj := map[string]any{}
	if err := binder(c, obj); err != nil {
		return nil, uuid.Nil, err
	}
	claims, exists := c.Get(self.cfg.ClaimsKey)
	if !exists {
		return nil, uuid.Nil, errors.New("authentication claims are missing")
	}
	jwtClaims, ok := claims.(jwt.MapClaims)
	if !ok {
		return nil, uuid.Nil, errors.New("invalid JWT claims")
	}
	claim, exists := jwtClaims[self.cfg.UserIDKey]
	if !exists {
		return nil, uuid.Nil, errors.New("invalid Id claim")
	}
	var id uuid.UUID
	switch value := claim.(type) {
	case string:
		parsedID, err := uuid.Parse(value)
		if err != nil {
			return nil, uuid.Nil, err
		}
		id = parsedID
	case uuid.UUID:
		id = value
	default:
		return nil, uuid.Nil, errors.New("invalid Id claim")
	}
	return obj, id, nil
}
