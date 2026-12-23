package handler

import (
	"net/http"

	gin "github.com/gin-gonic/gin"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	model "github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/app/service"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	utils "github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type User interface {
	RegisterUser(c *gin.Context)
	LoginUser(c *gin.Context)
	GetSelfInfo(c *gin.Context)
}

type userHandler struct {
	userService service.User
	cfg         config.Config
	response    utils.ResponseUtils
	logger      utils.LoggerUtils
}

func NewUserHandler(userService service.User,
	logger utils.LoggerUtils, response utils.ResponseUtils, cfg config.Config) User {
	return &userHandler{userService: userService, logger: logger, response: response, cfg: cfg}
}

// RegisterUser handles the HTTP request for creating a new user.
// @Summary Create User
// @Description RegisterUser handles the HTTP request for creating a new user.
// @Tags user
// @Accept application/json
// @Produce application/json
// @Param input body model.UserRegisterInput true "Input required"
// @Success 200 {object} model.UserResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/users/register [post]
func (self *userHandler) RegisterUser(c *gin.Context) {
	// Implementation for creating a new user
	input := &model.UserRegisterInput{}
	if err := c.ShouldBindJSON(input); err != nil {
		self.logger.WriteLogError(err.Error())
		c.AbortWithStatusJSON(http.StatusBadRequest, self.response.GetInputFieldError(err))
		return
	}
	res, err := self.userService.CreateUser(&model.User{
		Username: input.Username,
		Password: input.Password,
		Email:    input.Email,
		FName:    input.FName,
		MName:    input.MName,
		LName:    input.LName,
	})
	if err != nil {
		self.logger.WriteLogError(err.Error())
		resCode, response := self.response.GetErrorDB(err)
		c.AbortWithStatusJSON(resCode, response)
		return
	}
	c.JSON(http.StatusOK, model.NewUserResponse(res))
}

// LoginUser handles the HTTP request for user login.
// @Summary User Login
// @Description LoginUser handles the HTTP request for user login.
// @Tags user
// @Accept application/json
// @Produce application/json
// @Param input body model.UserLoginInput true "Input required"
// @Success 200 {object} model.UserResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/users/login [post]
func (self *userHandler) LoginUser(c *gin.Context) {
	// Implementation for user login
	input := &model.UserLoginInput{}
	if err := c.ShouldBindJSON(input); err != nil {
		self.logger.WriteLogError(err.Error())
		c.AbortWithStatusJSON(http.StatusBadRequest, self.response.GetInputFieldError(err))
		return
	}
	res, err := self.userService.Login(input.Username, input.Password)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		resCode, response := self.response.GetErrorLoginFailed()
		c.AbortWithStatusJSON(resCode, response)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetSelfInfo handles the HTTP request for retrieving the authenticated user's information.
// @Summary Get Self Info
// @Description GetSelfInfo handles the HTTP request for retrieving the authenticated user's information.
// @Tags user
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} model.UserResponse "Successful response"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal Server Error"
// @Router /v1/users/selfinfo [get]
func (self *userHandler) GetSelfInfo(c *gin.Context) {
	tokenClaims, exists := c.Get(self.cfg.ClaimsKey)
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorAuthHeaderMissing())
		return
	}
	claims, valid := tokenClaims.(jwt.MapClaims)
	if !valid {
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
		return
	}
	var userID uuid.UUID
	switch claim := claims[self.cfg.UserIDKey].(type) {
	case uuid.UUID:
		userID = claim
	case string:
		parsedID, err := uuid.Parse(claim)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
			return
		}
		userID = parsedID
	default:
		c.AbortWithStatusJSON(http.StatusUnauthorized, self.response.GetErrorJWTInvalid())
		return
	}
	user, err := self.userService.GetUserById(userID)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		response := self.response.GetErrorJWTInvalid()
		c.AbortWithStatusJSON(http.StatusUnauthorized, response)
		return
	}
	if user == nil {
		self.logger.WriteLogError("User not found for ID: " + userID.String())
		c.AbortWithStatusJSON(http.StatusNotFound, self.response.GetErrorUserNotFound())
		return
	}
	c.Set(self.cfg.UserIDKey, userID)
	c.JSON(http.StatusOK, user)
}
