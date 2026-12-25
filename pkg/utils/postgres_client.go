package utils

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migratePostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"gorm.io/driver/postgres"
	gorm "gorm.io/gorm"
)

type PostgresClientUtils interface {
	GetDB() (*gorm.DB, error)
	GetDNS() string
	GetConfigDB() *config.ConfigPostgres
	OpenDB() error
	CloseDB() error
	PingDB() error
	MigrateDBPostgres(migrationPath string, category MigrationCategory, step int) error
}

type MigrationCategory string

const (
	MigrationCategoryUp   MigrationCategory = "Up"
	MigrationCategoryDown MigrationCategory = "Down"
	MigrationCategoryStep MigrationCategory = "Step"
)

type postgresClientUtils struct {
	cfg         *config.Config
	cfgPostgres *config.ConfigPostgres
	cfgError    *config.ConfigError
	db          *gorm.DB
	openDB      func() (*gorm.DB, error)
	newMigrator func(string, string, *sql.DB) (postgresMigration, error)
}

type postgresMigration interface {
	Version() (uint, bool, error)
	Force(int) error
	Up() error
	Down() error
	Steps(int) error
	Close() (error, error)
}

func NewPostgresClientUtils(
	cfg *config.Config,
	cfgPostgres *config.ConfigPostgres,
	cfgError *config.ConfigError) PostgresClientUtils {
	return &postgresClientUtils{
		cfg:         cfg,
		cfgPostgres: cfgPostgres,
		cfgError:    cfgError,
	}
}

func (self *postgresClientUtils) GetDB() (*gorm.DB, error) {
	var err error = nil
	if self.db == nil {
		err = self.OpenDB()
	}
	return self.db, err
}

func (self *postgresClientUtils) GetDNS() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s", self.cfgPostgres.Host, self.cfgPostgres.User, self.cfgPostgres.Password, self.cfgPostgres.DBName, self.cfgPostgres.Port, self.cfgPostgres.SSLMode, self.cfgPostgres.Timezone)
}

func (self *postgresClientUtils) GetConfigDB() *config.ConfigPostgres {
	return self.cfgPostgres
}

func (self *postgresClientUtils) OpenDB() error {
	if self.db != nil {
		return nil
	}

	openDB := self.openDB
	if openDB == nil {
		openDB = func() (*gorm.DB, error) { return gorm.Open(postgres.Open(self.GetDNS())) }
	}
	db, err := openDB()
	if err != nil {
		return err
	}
	self.db = db
	return nil
}

func (self *postgresClientUtils) CloseDB() error {
	if self.db == nil {
		return nil
	}
	sqlDB, err := self.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (self *postgresClientUtils) PingDB() error {
	if self.db == nil {
		return fmt.Errorf("database is not open")
	}
	sqlDB, err := self.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

func (self *postgresClientUtils) MigrateDBPostgres(migrationPath string, category MigrationCategory, step int) error {
	if self.db == nil {
		return fmt.Errorf("database is not open")
	}
	sqlDB, err := self.db.DB()
	if err != nil {
		return err
	}
	migrateInstance, err := self.migrationFactory()(migrationPath, self.db.Name(), sqlDB)
	if err != nil {
		return err
	}
	closed := false
	defer func() {
		if !closed {
			_, _ = migrateInstance.Close()
			self.db = nil
		}
	}()

	// PostgreSQL rolls back a failed CREATE TABLE statement. If the first
	// migration was marked dirty before creating users, reset that version so
	// the corrected migration can be retried safely.
	if category != MigrationCategoryUp && category != MigrationCategoryDown && category != MigrationCategoryStep {
		return fmt.Errorf("unsupported migration category: %q", category)
	}
	version, dirty, err := migrateInstance.Version()
	if category == MigrationCategoryUp && err == nil && dirty && version == 1 {
		var usersTable *string
		if err := sqlDB.QueryRow("SELECT to_regclass('users')::text").Scan(&usersTable); err != nil {
			return err
		}
		if usersTable == nil {
			if err := migrateInstance.Force(0); err != nil {
				return err
			}
		}
	}

	switch category {
	case MigrationCategoryUp:
		step = 0
		err = migrateInstance.Up()
	case MigrationCategoryDown:
		step = 0
		err = migrateInstance.Down()
	case MigrationCategoryStep:
		err = migrateInstance.Steps(step)
	}
	if err == migrate.ErrNoChange {
		err = nil
	}
	if err != nil {
		return err
	}

	sourceCloseErr, databaseCloseErr := migrateInstance.Close()
	if closeErr := errors.Join(sourceCloseErr, databaseCloseErr); closeErr != nil {
		closed = true
		self.db = nil
		return closeErr
	}
	closed = true
	self.db = nil
	return self.OpenDB()
}

func (self *postgresClientUtils) migrationFactory() func(string, string, *sql.DB) (postgresMigration, error) {
	if self.newMigrator != nil {
		return self.newMigrator
	}
	return newPostgresMigrator
}

func newPostgresMigrator(migrationPath, dbName string, sqlDB *sql.DB) (postgresMigration, error) {
	if sqlDB == nil {
		return nil, fmt.Errorf("database is nil")
	}
	postgresDriver, err := migratePostgres.WithInstance(sqlDB, &migratePostgres.Config{})
	if err != nil {
		return nil, err
	}
	migration, err := migrate.NewWithDatabaseInstance(migrationPath, dbName, postgresDriver)
	if err != nil {
		return nil, err
	}
	return migration, nil
}
