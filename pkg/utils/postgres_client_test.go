package utils

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestNewPostgresClientUtils(t *testing.T) {
	cfgPostgres := config.ConfigPostgres{
		Host: "db.example.com", User: "app", Password: "secret",
		DBName: "app_db", Port: 5544, SSLMode: "require", Timezone: "Asia/Kuala_Lumpur",
	}

	utils := NewPostgresClientUtils(config.Config{}, cfgPostgres, config.ConfigError{})
	require.NotNil(t, utils)
	assert.IsType(t, &postgresClientUtils{}, utils)
	assert.Equal(t, "host=db.example.com user=app password=secret dbname=app_db port=5544 sslmode=require TimeZone=Asia/Kuala_Lumpur", utils.GetDNS())
	_, err := utils.(*postgresClientUtils).openDB("not a valid PostgreSQL DSN")
	assert.Error(t, err)
}

func TestPostgresClientUtils_GetDNS(t *testing.T) {
	utils := &postgresClientUtils{cfgPostgres: config.ConfigPostgres{
		Host: "localhost", User: "admin", Password: "p@ss word",
		DBName: "bookmark", Port: 5432, SSLMode: "disable", Timezone: "UTC",
	}}

	assert.Equal(t, "host=localhost user=admin password=p@ss word dbname=bookmark port=5432 sslmode=disable TimeZone=UTC", utils.GetDNS())
}

func TestPostgresClientUtils_NewPostgresClient(t *testing.T) {
	utils := NewPostgresClientUtils(config.Config{}, config.ConfigPostgres{
		Host: "localhost", User: "test", Password: "test",
		DBName: "test", Port: 5432, SSLMode: "disable", Timezone: "UTC",
	}, config.ConfigError{}).(*postgresClientUtils)

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	wantDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	wantDNS := utils.GetDNS()
	utils.openDB = func(gotDNS string) (*gorm.DB, error) {
		assert.Equal(t, wantDNS, gotDNS)
		return wantDB, nil
	}

	db, err := utils.NewPostgresClient()
	require.NoError(t, err)
	assert.Same(t, wantDB, db)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresClientUtils_NewPostgresClientReturnsError(t *testing.T) {
	utils := NewPostgresClientUtils(config.Config{}, config.ConfigPostgres{}, config.ConfigError{}).(*postgresClientUtils)
	wantErr := errors.New("postgres unavailable")
	utils.openDB = func(string) (*gorm.DB, error) { return nil, wantErr }

	db, err := utils.NewPostgresClient()
	assert.Nil(t, db)
	assert.ErrorIs(t, err, wantErr)
}

func TestPostgresClientUtils_CloseDB(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	require.NoError(t, err)

	mock.ExpectClose()
	require.NoError(t, NewPostgresClientUtils(config.Config{}, config.ConfigPostgres{}, config.ConfigError{}).CloseDB(db))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresClientUtils_PingDB(t *testing.T) {
	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	mock.ExpectPing()
	require.NoError(t, NewPostgresClientUtils(config.Config{}, config.ConfigPostgres{}, config.ConfigError{}).PingDB(db))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresClientUtils_DBMethodsReturnErrorForInvalidDB(t *testing.T) {
	utils := NewPostgresClientUtils(config.Config{}, config.ConfigPostgres{}, config.ConfigError{})
	db := &gorm.DB{Config: &gorm.Config{}}

	assert.Error(t, utils.CloseDB(db))
	assert.Error(t, utils.PingDB(db))
}
