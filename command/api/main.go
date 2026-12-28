package main

// cspell:ignore pvlearning ebvn
import (
	"fmt"

	"github.com/google/uuid"

	"github.com/pvlearning002/ebvn_assignment/internal/api"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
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
	logger := utils.NewLoggerUtils()
	stringUtils := utils.NewStringUtils(*cfg, *cfgError, logger)
	redisUtils := utils.NewRedisClientUtils(*cfg, *cfgRedis, *cfgError)
	request := utils.NewRequestUtils(*cfg, *cfgError)
	response := utils.NewResponseUtils(*cfgError)
	jwtGenerator, _ := utils.NewJwtGeneratorUtilsDefault()
	jwtValidator, _ := utils.NewJwtValidatorUtils(cfg.PublicKeyPath)
	postgresDB := utils.NewPostgresClientUtils(cfg, cfgPostgres, cfgError)

	if cfg.InstanceID == cfg.StringEmpty {
		cfg.InstanceID = uuid.Must(uuid.NewV7()).String()
	}

	logger.SetLogLevel(cfg.LogLevel)

	err := postgresDB.OpenDB()
	if err != nil {
		panic(fmt.Errorf("Cannot connect to postgres sql: %w", err))
	}
	if err := postgresDB.MigrateDBPostgres(cfg.MigrationPath, utils.MigrationCategoryUp, 0); err != nil {
		panic(fmt.Errorf("run postgres migrations from %q: %w", cfg.MigrationPath, err))
	}

	engine, err := api.NewEngine(cfg, cfgStatus, cfgError, cfgPaths, cfgHealthCheck, cfgParameter, &stringUtils, &redisUtils, &request, &response, &logger, &jwtGenerator, &jwtValidator, &postgresDB)
	if err != nil {
		panic(fmt.Errorf("Initialize API failed: %w", err))
	}
	if err := engine.Start(); err != nil {
		panic(err)
	}
}
