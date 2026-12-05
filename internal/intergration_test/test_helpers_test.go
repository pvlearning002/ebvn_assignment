package intergrationtest_test

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/api"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupIntegrationAPI(t *testing.T) (*miniredis.Miniredis, api.Engine, *config.Config, *config.ConfigPaths, *config.ConfigHealthCheck) {
	t.Helper()

	redisServer := miniredis.RunT(t)
	cfg := config.CreateNewConfig()
	cfg.InstanceID = uuid.NewString()
	cfgStatus := config.CreateNewConfigStatus()
	cfgError := config.CreateNewConfigError()
	cfgPaths := config.CreateNewConfigPaths()
	cfgHealthCheck := config.CreateNewConfigHealthCheck()
	cfgParameter := config.CreateNewConfigParameter()
	cfgRedis := config.ConfigRedis{Address: redisServer.Addr()}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open integration database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("migrate integration database: %v", err)
	}

	logger := utils.NewLoggerUtils()
	response := utils.NewResponseUtils(*cfgError)
	stringUtils := utils.NewStringUtils(*cfg, *cfgError, logger)
	redisUtils := utils.NewRedisClientUtils(*cfg, cfgRedis, *cfgError)
	engine := api.NewEngine(
		cfg,
		cfgStatus,
		cfgError,
		cfgPaths,
		cfgHealthCheck,
		cfgParameter,
		&stringUtils,
		&redisUtils,
		&response,
		&logger,
		db,
	)

	return redisServer, engine, cfg, cfgPaths, cfgHealthCheck
}
