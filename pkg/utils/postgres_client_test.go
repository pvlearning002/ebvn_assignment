package utils

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-migrate/migrate/v4"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type postgresMigrationMock struct {
	version          uint
	dirty            bool
	versionErr       error
	forceErr         error
	upErr            error
	downErr          error
	stepErr          error
	sourceCloseErr   error
	databaseCloseErr error
	forceCalls       int
	downCalls        int
	closeCalls       int
	stepCalls        []int
}

func (m *postgresMigrationMock) Version() (uint, bool, error) {
	return m.version, m.dirty, m.versionErr
}
func (m *postgresMigrationMock) Force(int) error { m.forceCalls++; return m.forceErr }
func (m *postgresMigrationMock) Up() error       { return m.upErr }
func (m *postgresMigrationMock) Down() error     { m.downCalls++; return m.downErr }
func (m *postgresMigrationMock) Steps(step int) error {
	m.stepCalls = append(m.stepCalls, step)
	return m.stepErr
}
func (m *postgresMigrationMock) Close() (error, error) {
	m.closeCalls++
	return m.sourceCloseErr, m.databaseCloseErr
}

func postgresTestDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()
	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{DisableAutomaticPing: true})
	require.NoError(t, err)
	return db, mock
}

func TestPostgresClientUtils_GetDNS(t *testing.T) {
	client := &postgresClientUtils{cfgPostgres: &config.ConfigPostgres{
		Host: "localhost", User: "admin", Password: "p@ss word",
		DBName: "bookmark", Port: 5432, SSLMode: "disable", Timezone: "UTC",
	}}

	assert.Equal(t, "host=localhost user=admin password=p@ss word dbname=bookmark port=5432 sslmode=disable TimeZone=UTC", client.GetDNS())
}

func TestPostgresClientUtils_ConstructorAndDBAccessors(t *testing.T) {
	cfg := &config.Config{}
	cfgPostgres := &config.ConfigPostgres{}
	cfgError := &config.ConfigError{}
	client := NewPostgresClientUtils(cfg, cfgPostgres, cfgError).(*postgresClientUtils)
	assert.Same(t, cfgPostgres, client.GetConfigDB())
	assert.NotNil(t, client.migrationFactory())

	db, _ := postgresTestDB(t)
	client.openDB = func() (*gorm.DB, error) { return db, nil }
	got, err := client.GetDB()
	require.NoError(t, err)
	assert.Same(t, db, got)
	assert.Same(t, db, client.db)
}

func TestPostgresClientUtils_OpenDB(t *testing.T) {
	db, _ := postgresTestDB(t)
	t.Run("already open", func(t *testing.T) {
		client := &postgresClientUtils{db: db}
		assert.NoError(t, client.OpenDB())
	})
	t.Run("open error", func(t *testing.T) {
		wantErr := errors.New("open failed")
		client := &postgresClientUtils{openDB: func() (*gorm.DB, error) { return nil, wantErr }}
		assert.ErrorIs(t, client.OpenDB(), wantErr)
		assert.Nil(t, client.db)
	})
	t.Run("opens database", func(t *testing.T) {
		client := &postgresClientUtils{openDB: func() (*gorm.DB, error) { return db, nil }}
		assert.NoError(t, client.OpenDB())
		assert.Same(t, db, client.db)
	})
	t.Run("default connection attempt reports error", func(t *testing.T) {
		client := &postgresClientUtils{cfgPostgres: &config.ConfigPostgres{
			Host: "127.0.0.1", Port: 1, User: "test", Password: "test", DBName: "test", SSLMode: "disable",
		}}
		assert.Error(t, client.OpenDB())
		assert.Nil(t, client.db)
	})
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
	assert.EqualError(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0), "database is not open")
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
	assert.Error(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0))
}

func TestPostgresClientUtils_NewPostgresMigrator(t *testing.T) {
	_, err := newPostgresMigrator("file://../../migrations", "test", nil)
	require.Error(t, err)

	closedSQLDB, closedMock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
	require.NoError(t, err)
	closedMock.ExpectPing().WillReturnError(errors.New("ping failed"))
	_, err = newPostgresMigrator("file://../../migrations", "test", closedSQLDB)
	require.Error(t, err)
	require.NoError(t, closedMock.ExpectationsWereMet())
	closedMock.ExpectClose()
	require.NoError(t, closedSQLDB.Close())

	db, sqlMock := postgresTestDB(t)
	sqlMock.ExpectQuery("SELECT CURRENT_DATABASE\\(\\)").WillReturnRows(sqlmock.NewRows([]string{"current_database"}).AddRow("test"))
	sqlMock.ExpectQuery("SELECT CURRENT_SCHEMA\\(\\)").WillReturnRows(sqlmock.NewRows([]string{"current_schema"}).AddRow("public"))
	sqlMock.ExpectExec("SELECT pg_advisory_lock\\(\\$1\\)").WithArgs(sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMock.ExpectQuery("SELECT COUNT\\(1\\) FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	sqlMock.ExpectExec("CREATE TABLE IF NOT EXISTS \\\"public\\\".\\\"schema_migrations\\\"").WillReturnResult(sqlmock.NewResult(0, 0))
	sqlMock.ExpectExec("SELECT pg_advisory_unlock\\(\\$1\\)").WithArgs(sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMock.ExpectClose()
	sqlDB, err := db.DB()
	require.NoError(t, err)
	runner, err := newPostgresMigrator("file://../../migrations", db.Name(), sqlDB)
	require.NoError(t, err)
	sourceErr, databaseErr := runner.Close()
	assert.NoError(t, sourceErr)
	assert.NoError(t, databaseErr)
}

func TestPostgresClientUtils_NewPostgresMigratorSourceError(t *testing.T) {
	db, sqlMock := postgresTestDB(t)
	sqlMock.ExpectQuery("SELECT CURRENT_DATABASE\\(\\)").WillReturnRows(sqlmock.NewRows([]string{"current_database"}).AddRow("test"))
	sqlMock.ExpectQuery("SELECT CURRENT_SCHEMA\\(\\)").WillReturnRows(sqlmock.NewRows([]string{"current_schema"}).AddRow("public"))
	sqlMock.ExpectExec("SELECT pg_advisory_lock\\(\\$1\\)").WithArgs(sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMock.ExpectQuery("SELECT COUNT\\(1\\) FROM information_schema.tables").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	sqlMock.ExpectExec("SELECT pg_advisory_unlock\\(\\$1\\)").WithArgs(sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	sqlDB, err := db.DB()
	require.NoError(t, err)
	_, err = newPostgresMigrator("unknown://does-not-exist", db.Name(), sqlDB)
	require.Error(t, err)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestPostgresClientUtils_MigrateDBPostgres(t *testing.T) {
	t.Run("down category runs down migrations", func(t *testing.T) {
		db, _ := postgresTestDB(t)
		migration := &postgresMigrationMock{}
		client := &postgresClientUtils{db: db, openDB: func() (*gorm.DB, error) { return db, nil }}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }

		require.NoError(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryDown, 99))
		assert.Equal(t, 1, migration.downCalls)
	})

	t.Run("rejects unsupported category", func(t *testing.T) {
		db, _ := postgresTestDB(t)
		migration := &postgresMigrationMock{}
		client := &postgresClientUtils{db: db}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }

		require.EqualError(t, client.MigrateDBPostgres("file://migrations", MigrationCategory("invalid"), 0), `unsupported migration category: "invalid"`)
		assert.Equal(t, 1, migration.closeCalls)
	})

	t.Run("step category passes the requested step", func(t *testing.T) {
		db, _ := postgresTestDB(t)
		migration := &postgresMigrationMock{}
		client := &postgresClientUtils{db: db, openDB: func() (*gorm.DB, error) { return db, nil }}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }

		require.NoError(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryStep, 2))
		assert.Equal(t, []int{2}, migration.stepCalls)
	})

	t.Run("no change closes migration and reopens database", func(t *testing.T) {
		db, _ := postgresTestDB(t)
		migration := &postgresMigrationMock{upErr: migrate.ErrNoChange}
		reopenedDB, _ := postgresTestDB(t)
		client := &postgresClientUtils{db: db, openDB: func() (*gorm.DB, error) { return reopenedDB, nil }}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }

		require.NoError(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0))
		assert.Equal(t, 1, migration.closeCalls)
		assert.Same(t, reopenedDB, client.db)
	})

	t.Run("dirty initial migration gets reset when users table is absent", func(t *testing.T) {
		db, sqlMock := postgresTestDB(t)
		sqlMock.ExpectQuery("SELECT to_regclass\\('users'\\)::text").WillReturnRows(sqlmock.NewRows([]string{"to_regclass"}).AddRow(nil))
		migration := &postgresMigrationMock{version: 1, dirty: true}
		client := &postgresClientUtils{db: db, openDB: func() (*gorm.DB, error) { return db, nil }}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }

		require.NoError(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0))
		assert.Equal(t, 1, migration.forceCalls)
		require.NoError(t, sqlMock.ExpectationsWereMet())
	})

	t.Run("dirty migration with existing table is not reset", func(t *testing.T) {
		db, sqlMock := postgresTestDB(t)
		sqlMock.ExpectQuery("SELECT to_regclass\\('users'\\)::text").WillReturnRows(sqlmock.NewRows([]string{"to_regclass"}).AddRow("users"))
		migration := &postgresMigrationMock{version: 1, dirty: true}
		client := &postgresClientUtils{db: db, openDB: func() (*gorm.DB, error) { return db, nil }}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }

		require.NoError(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0))
		assert.Zero(t, migration.forceCalls)
		require.NoError(t, sqlMock.ExpectationsWereMet())
	})

	t.Run("propagates migration setup, version, force, and up errors", func(t *testing.T) {
		setupErr := errors.New("setup failed")
		forceErr := errors.New("force failed")
		upErr := errors.New("up failed")
		cases := []struct {
			name                 string
			migration            *postgresMigrationMock
			factoryErr           error
			wantErr              error
			expectUserTableQuery bool
		}{
			{name: "setup", factoryErr: setupErr, wantErr: setupErr},
			{name: "version query", migration: &postgresMigrationMock{version: 1, dirty: true}, wantErr: errors.New("query failed"), expectUserTableQuery: true},
			{name: "force", migration: &postgresMigrationMock{version: 1, dirty: true, forceErr: forceErr}, wantErr: forceErr, expectUserTableQuery: true},
			{name: "up", migration: &postgresMigrationMock{upErr: upErr}, wantErr: upErr},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				db, sqlMock := postgresTestDB(t)
				if tc.expectUserTableQuery {
					if tc.name == "version query" {
						sqlMock.ExpectQuery("SELECT to_regclass\\('users'\\)::text").WillReturnError(tc.wantErr)
					} else {
						sqlMock.ExpectQuery("SELECT to_regclass\\('users'\\)::text").WillReturnRows(sqlmock.NewRows([]string{"to_regclass"}).AddRow(nil))
					}
				}
				client := &postgresClientUtils{db: db, newMigrator: func(string, string, *sql.DB) (postgresMigration, error) { return tc.migration, tc.factoryErr }}
				err := client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0)
				require.ErrorIs(t, err, tc.wantErr)
				require.NoError(t, sqlMock.ExpectationsWereMet())
			})
		}
	})

	t.Run("reports migration close and database reopen errors", func(t *testing.T) {
		db, _ := postgresTestDB(t)
		closeErr := errors.New("close failed")
		migration := &postgresMigrationMock{sourceCloseErr: closeErr}
		client := &postgresClientUtils{db: db}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }
		require.ErrorIs(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0), closeErr)
		assert.Nil(t, client.db)

		db, _ = postgresTestDB(t)
		openErr := errors.New("reopen failed")
		migration = &postgresMigrationMock{}
		client = &postgresClientUtils{db: db, openDB: func() (*gorm.DB, error) { return nil, openErr }}
		client.newMigrator = func(string, string, *sql.DB) (postgresMigration, error) { return migration, nil }
		require.ErrorIs(t, client.MigrateDBPostgres("file://migrations", MigrationCategoryUp, 0), openErr)
		assert.Nil(t, client.db)
	})
}
