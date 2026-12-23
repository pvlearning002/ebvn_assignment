package main

// cspell:ignore pvlearning ebvn
import (
	"fmt"

	"github.com/google/uuid"

	"github.com/pvlearning002/ebvn_assignment/internal/api"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// @title Bookmark Management API
// @version 1.0.0
// @description This is a sample server for managing bookmarks.
// @host localhost:8080
//	@securityDefinitions.apikey BearerAuth
//	@in header
//	@name Authorization
// @BasePath /

func main() {
	cfg := config.CreateNewConfig()
	cfgStatus := config.CreateNewConfigStatus()
	cfgError := config.CreateNewConfigError()
	cfgPaths := config.CreateNewConfigPaths()
	cfgHealthCheck := config.CreateNewConfigHealthCheck()
	cfgParameter := config.CreateNewConfigParameter()
	cfgRedis := config.CreateNewConfigRedis()
	cfgPostgres := config.CreateNewConfigPostgres()
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
		cfgPostgres.Host,
		cfgPostgres.User,
		cfgPostgres.Password,
		cfgPostgres.DBName,
		cfgPostgres.Port,
		cfgPostgres.SSLMode,
		cfgPostgres.Timezone,
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Errorf("connect to PostgreSQL: %w", err))
	}
	logger := utils.NewLoggerUtils()
	stringUtils := utils.NewStringUtils(*cfg, *cfgError, logger)
	redisUtils := utils.NewRedisClientUtils(*cfg, *cfgRedis, *cfgError)
	response := utils.NewResponseUtils(*cfgError)

	if cfg.InstanceID == cfg.StringEmpty {
		cfg.InstanceID = uuid.New().String()
	}

	logger.SetLogLevel(cfg.LogLevel)

	jwtGenerator, _ := utils.NewJwtGeneratorUtilsDefault()

	engine, err := api.NewEngine(cfg, cfgStatus, cfgError, cfgPaths, cfgHealthCheck, cfgParameter, &stringUtils, &redisUtils, &response, &logger, &jwtGenerator, db)
	if err != nil {
		panic(fmt.Errorf("initialize API: %w", err))
	}
	if err := engine.Start(); err != nil {
		panic(err)
	}
}
