package intergrationtest_test

import (
	"path/filepath"
	"strings"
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

// sqlitePostgresClient adapts the in-memory test database to the database
// interface used by the API. Integration tests do not open a real Postgres DB.
type sqlitePostgresClient struct {
	db     *gorm.DB
	config *config.ConfigPostgres
}

func (c *sqlitePostgresClient) GetDB() (*gorm.DB, error)            { return c.db, nil }
func (c *sqlitePostgresClient) GetDNS() string                      { return "sqlite::memory:" }
func (c *sqlitePostgresClient) GetConfigDB() *config.ConfigPostgres { return c.config }
func (c *sqlitePostgresClient) OpenDB() error                       { return nil }
func (c *sqlitePostgresClient) CloseDB() error                      { return nil }
func (c *sqlitePostgresClient) PingDB() error                       { return nil }
func (c *sqlitePostgresClient) MigrateDBPostgres(string, utils.MigrationCategory, int) error {
	return nil
}

func setupIntegrationAPI(t *testing.T) (*miniredis.Miniredis, api.Engine, *config.Config, *config.ConfigPaths, *config.ConfigHealthCheck) {
	t.Helper()

	redisServer := miniredis.RunT(t)
	cfg := config.CreateNewConfig()
	cfg.PrivateKeyPath = filepath.Join("..", "..", "private.pem")
	cfg.PublicKeyPath = filepath.Join("..", "..", "public.pem")
	cfg.InstanceID = uuid.Must(uuid.NewV7()).String()
	cfgStatus := config.CreateNewConfigStatus()
	cfgError := config.CreateNewConfigError()
	cfgPaths := config.CreateNewConfigPaths()
	cfgHealthCheck := config.CreateNewConfigHealthCheck()
	cfgParameter := config.CreateNewConfigParameter()
	cfgRedis := config.ConfigRedis{Address: redisServer.Addr()}
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		// mattn/go-sqlite3 is CGO-backed. Keep the integration suite usable in
		// environments that intentionally build Go with CGO disabled.
		if strings.Contains(err.Error(), "go-sqlite3 requires cgo to work") {
			t.Skip("SQLite integration tests require CGO_ENABLED=1 and a C compiler")
		}
		t.Fatalf("open integration database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("migrate integration database: %v", err)
	}
	var postgresClient utils.PostgresClientUtils = &sqlitePostgresClient{
		db:     db,
		config: config.CreateNewConfigPostgres(),
	}

	logger := utils.NewLoggerUtils()
	response := utils.NewResponseUtils(*cfgError)
	request := utils.NewRequestUtils(*cfg, *cfgError)
	stringUtils := utils.NewStringUtils(*cfg, *cfgError, logger)
	redisUtils := utils.NewRedisClientUtils(*cfg, cfgRedis, *cfgError)
	jwtGenerator, err := utils.NewJwtGeneratorUtils(cfg.PrivateKeyPath)
	if err != nil {
		t.Fatalf("initialize integration JWT generator: %v", err)
	}
	jwtValidator, err := utils.NewJwtValidatorUtils(cfg.PublicKeyPath)
	if err != nil {
		t.Fatalf("initialize integration JWT validator: %v", err)
	}
	engine, err := api.NewEngine(
		cfg,
		cfgStatus,
		cfgError,
		cfgPaths,
		cfgHealthCheck,
		cfgParameter,
		&stringUtils,
		&redisUtils,
		&request,
		&response,
		&logger,
		&jwtGenerator,
		&jwtValidator,
		&postgresClient,
	)
	if err != nil {
		t.Fatalf("initialize integration API: %v", err)
	}

	return redisServer, engine, cfg, cfgPaths, cfgHealthCheck
}
