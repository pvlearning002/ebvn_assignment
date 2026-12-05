package utils

import (
	"fmt"

	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"gorm.io/driver/postgres"
	gorm "gorm.io/gorm"
)

type PostgresClientUtils interface {
	GetDNS() string
	NewPostgresClient() (*gorm.DB, error)
	CloseDB(db *gorm.DB) error
	PingDB(db *gorm.DB) error
}

type postgresClientUtils struct {
	cfg         config.Config
	cfgPostgres config.ConfigPostgres
	cfgError    config.ConfigError
	openDB      func(string) (*gorm.DB, error)
}

func NewPostgresClientUtils(
	cfg config.Config,
	cfgPostgres config.ConfigPostgres,
	cfgError config.ConfigError) PostgresClientUtils {
	return &postgresClientUtils{
		cfg:         cfg,
		cfgPostgres: cfgPostgres,
		cfgError:    cfgError,
		openDB: func(dns string) (*gorm.DB, error) {
			return gorm.Open(postgres.Open(dns))
		},
	}
}

func (self *postgresClientUtils) GetDNS() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s", self.cfgPostgres.Host, self.cfgPostgres.User, self.cfgPostgres.Password, self.cfgPostgres.DBName, self.cfgPostgres.Port, self.cfgPostgres.SSLMode, self.cfgPostgres.Timezone)
}

func (self *postgresClientUtils) NewPostgresClient() (*gorm.DB, error) {
	dns := self.GetDNS()
	db, err := self.openDB(dns)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func (self *postgresClientUtils) CloseDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (self *postgresClientUtils) PingDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
