package utils

import (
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
	MigrateDBPostgres(migrationPath string) error
}

type postgresClientUtils struct {
	cfg         *config.Config
	cfgPostgres *config.ConfigPostgres
	cfgError    *config.ConfigError
	db          *gorm.DB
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

	db, err := gorm.Open(postgres.Open(self.GetDNS()))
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

func (self *postgresClientUtils) MigrateDBPostgres(migrationPath string) error {
	if self.db == nil {
		return fmt.Errorf("database is not open")
	}
	sqlDB, err := self.db.DB()
	if err != nil {
		return err
	}
	postgresDriver, err := migratePostgres.WithInstance(sqlDB, &migratePostgres.Config{})
	if err != nil {
		return err
	}
	migrateInstance, err := migrate.NewWithDatabaseInstance(migrationPath, self.db.Name(), postgresDriver)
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
	version, dirty, err := migrateInstance.Version()
	if err == nil && dirty && version == 1 {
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

	err = migrateInstance.Up()
	if err == migrate.ErrNoChange {
		err = nil
	}
	if err != nil {
		return err
	}

	if _, err := migrateInstance.Close(); err != nil {
		closed = true
		self.db = nil
		return err
	}
	closed = true
	self.db = nil
	return self.OpenDB()
}
