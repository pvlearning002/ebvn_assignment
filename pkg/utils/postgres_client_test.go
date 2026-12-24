package utils

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPostgresClientUtils_GetDNS(t *testing.T) {
	client := &postgresClientUtils{cfgPostgres: &config.ConfigPostgres{
		Host: "localhost", User: "admin", Password: "p@ss word",
		DBName: "bookmark", Port: 5432, SSLMode: "disable", Timezone: "UTC",
	}}

	assert.Equal(t, "host=localhost user=admin password=p@ss word dbname=bookmark port=5432 sslmode=disable TimeZone=UTC", client.GetDNS())
}

func TestPostgresClientUtils_CloseDBWithoutDatabase(t *testing.T) {
	client := &postgresClientUtils{}
	assert.NoError(t, client.CloseDB())
}

func TestPostgresClientUtils_PingDBWithoutDatabase(t *testing.T) {
	client := &postgresClientUtils{}
	assert.EqualError(t, client.PingDB(), "database is not open")
}

func TestPostgresClientUtils_MigrateDBPostgresWithoutDatabase(t *testing.T) {
	client := &postgresClientUtils{}
	assert.EqualError(t, client.MigrateDBPostgres("file://migrations"), "database is not open")
}

func TestPostgresClientUtils_CloseDB(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	client := &postgresClientUtils{db: db}
	mock.ExpectClose()
	require.NoError(t, client.CloseDB())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresClientUtils_PingDB(t *testing.T) {
	sqlDB, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)

	client := &postgresClientUtils{db: db}
	mock.ExpectPing()
	require.NoError(t, client.PingDB())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPostgresClientUtils_DBMethodsReturnErrorForInvalidDatabase(t *testing.T) {
	client := &postgresClientUtils{db: &gorm.DB{Config: &gorm.Config{}}}

	assert.Error(t, client.CloseDB())
	assert.Error(t, client.PingDB())
	assert.Error(t, client.MigrateDBPostgres("file://migrations"))
}
