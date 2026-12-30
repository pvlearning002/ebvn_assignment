package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	// cSpell:ignore pvlearning ebvn
	"github.com/pvlearning002/ebvn_assignment/docs"
	"github.com/pvlearning002/ebvn_assignment/internal/api/middleware"
	"github.com/pvlearning002/ebvn_assignment/internal/app/handler"
	"github.com/pvlearning002/ebvn_assignment/internal/app/repository"
	repository_bookmark "github.com/pvlearning002/ebvn_assignment/internal/app/repository/bookmark"
	repository_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	service "github.com/pvlearning002/ebvn_assignment/internal/app/service"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Engine interface {
	Start() error
	ServeHTTP(w http.ResponseWriter, r *http.Request)
}

type engine struct {
	app            *gin.Engine
	cfg            *config.Config
	cfgStatus      *config.ConfigStatus
	cfgError       *config.ConfigError
	cfgPaths       *config.ConfigPaths
	cfgHealthCheck *config.ConfigHealthCheck
	cfgParameter   *config.ConfigParameter
	stringUtils    *utils.StringUtils
	redisUtils     *utils.RedisClientUtils
	request        *utils.RequestUtils
	response       *utils.ResponseUtils
	logger         *utils.LoggerUtils
	jwtGenerator   *utils.JwtGeneratorUtils
	jwtValidator   *utils.JwtValidatorUtils
	postgresDB     *utils.PostgresClientUtils
}

func NewEngine(cfg *config.Config,
	cfgStatus *config.ConfigStatus,
	cfgError *config.ConfigError,
	cfgPaths *config.ConfigPaths,
	cfgHealthCheck *config.ConfigHealthCheck,
	cfgParameter *config.ConfigParameter,
	stringUtils *utils.StringUtils,
	redisUtils *utils.RedisClientUtils,
	request *utils.RequestUtils,
	response *utils.ResponseUtils,
	logger *utils.LoggerUtils,
	jwtGenerator *utils.JwtGeneratorUtils,
	jwtValidator *utils.JwtValidatorUtils,
	postgresDB *utils.PostgresClientUtils,
) (Engine, error) {
	app := &engine{
		app:            gin.Default(),
		cfg:            cfg,
		cfgStatus:      cfgStatus,
		cfgError:       cfgError,
		cfgPaths:       cfgPaths,
		cfgHealthCheck: cfgHealthCheck,
		cfgParameter:   cfgParameter,
		stringUtils:    stringUtils,
		redisUtils:     redisUtils,
		request:        request,
		response:       response,
		logger:         logger,
		jwtGenerator:   jwtGenerator,
		jwtValidator:   jwtValidator,
		postgresDB:     postgresDB,
	}

	app.initRoutes()
	return app, nil
}

// Start starts the HTTP server on the specified port.
func (self *engine) Start() error {
	return self.app.Run(":" + strconv.Itoa(self.cfg.AppPort))
}

// ServeHTTP implements the http.Handler interface, allowing the engine to be used as an HTTP handler.
func (self *engine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	self.app.ServeHTTP(w, r)
}

func (self *engine) initData(userRepo repository_user.UserRepository) error {
	// Init admin user
	if userRepo == nil {
		userRepo = repository_user.NewUserRepositoryPostgres(*self.postgresDB, self.logger, *self.stringUtils, self.cfgError)
	}
	if _, err := userRepo.InitAdminUser(); err != nil {
		(*self.logger).WriteLogError(err.Error())
		return err
	}
	return nil
}

// initRoutes initializes the routes for the API engine.
func (self *engine) initRoutes() {
	docs.SwaggerInfo.BasePath = self.cfg.BasePath
	// Initialize gen pass service
	genPassService := service.NewGenPass(*self.cfg, *self.logger, *self.stringUtils)
	// Initialize gen pass handler
	genPassHandler := handler.NewGenPass(genPassService, *self.cfg, *self.logger, *self.response)

	// Initialize health check service
	healthCheckService := service.NewHealthCheck(*self.cfg, *self.cfgStatus, *self.cfgHealthCheck, *self.redisUtils)
	// Initialize health check handler
	healthCheckHandler := handler.NewHealthCheck(healthCheckService, *self.cfg, *self.response, *self.logger)

	urlStorage := repository.NewURLStorage(*self.redisUtils)
	// Initialize shorten URL service
	shortenURLService := service.NewShortenURLService(urlStorage, *self.cfg, *self.logger, *self.stringUtils)
	// Initialize shorten URL handler
	shortenURLHandler := handler.NewShortenURLHandler(shortenURLService, *self.cfg, *self.cfgError, *self.response, *self.cfgParameter, *self.logger)

	userRepo := repository_user.NewUserRepositoryPostgres(*self.postgresDB, self.logger, *self.stringUtils, self.cfgError)
	// Initialize user service
	userService := service.NewUserService(userRepo, *self.stringUtils, *self.cfg, *self.logger, *self.jwtGenerator, *self.cfgError)

	bookmarkRepo := repository_bookmark.NewBookmarkRepositoryPostgres(*self.postgresDB, self.logger, *self.stringUtils, self.cfgError)

	bookmarkService := service.NewBookmarkService(bookmarkRepo, userRepo, shortenURLService, *self.request, *self.logger)

	bookmarkHandler := handler.NewBookmarkHandler(bookmarkService, *self.logger, *self.request, *self.response, *self.cfg)

	// init data
	err := self.initData(userRepo)
	if err != nil {
		(*self.logger).WriteLogError(err.Error())
	}
	// Initialize user handler
	userHandler := handler.NewUserHandler(userService, *self.logger, *self.request, *self.response, *self.cfg)
	// Keep Swagger accessible without an Authorization header.
	self.app.GET(self.cfgPaths.PathSwagger, ginSwagger.WrapHandler(swaggerFiles.Handler))

	jwtMiddleWare := middleware.NewJwtAuth(*self.jwtValidator, *self.response, *self.cfg)

	// Register gen pass route
	self.app.GET(self.cfgPaths.PathGetGenPass, genPassHandler.GeneratePassword)
	// Register health check route
	self.app.GET(self.cfgPaths.PathGetHealthCheck, healthCheckHandler.GenerateHealthCheck)
	// Register shorten URL route
	self.app.POST(self.cfgPaths.PathPostShortenURL, shortenURLHandler.CreateShortenLink)
	// Register redirect route
	self.app.GET(self.cfgPaths.PathGetURL, shortenURLHandler.RedirectToOriginalURL)
	// Register user registration route
	self.app.POST(self.cfgPaths.PathPostUserRegister, userHandler.RegisterUser)
	// Register user login route
	self.app.POST(self.cfgPaths.PathPostUserLogin, userHandler.LoginUser)
	// Register authenticated self-info route
	self.app.GET(self.cfgPaths.PathGetSelfInfo, jwtMiddleWare.JWTAuthMiddleware(), userHandler.GetSelfInfo)

	self.app.POST(self.cfgPaths.PathPostBookmarkCreate, jwtMiddleWare.JWTAuthMiddleware(), bookmarkHandler.CreateBookmark)

	self.app.GET(self.cfgPaths.PathGetBookmarkListPaging, jwtMiddleWare.JWTAuthMiddleware(), bookmarkHandler.GetBookmarksPaging)

}
