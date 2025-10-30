package tests

import (
	"context"
	"databasus-backend/internal/config"
	"databasus-backend/internal/features/databases"
	chtypes "databasus-backend/internal/features/databases/databases/clickhouse"
	"databasus-backend/internal/util/logger"
	"databasus-backend/internal/util/tools"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Test_ClickHouseConnection_SuccessfulConnection tests successful connections to ClickHouse
func Test_ClickHouseConnection_SuccessfulConnection(t *testing.T) {
	env := config.GetEnv()
	cases := []struct {
		name    string
		version string
		port    string
	}{
		{"ClickHouse 22.3", "22.3", env.TestClickHouse22_3Port},
		{"ClickHouse 23.8", "23.8", env.TestClickHouse23_8Port},
		{"ClickHouse 24.3", "24.3", env.TestClickHouse24_3Port},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dbName := "testdb"
			portInt, err := strconv.Atoi(tc.port)
			assert.NoError(t, err)

			chDb := &chtypes.ClickHouseDatabase{
				ID:       uuid.New(),
				Version:  tools.GetClickHouseVersionEnum(tc.version),
				Host:     "localhost",
				Port:     portInt,
				Username: "testuser",
				Password: "testpassword",
				Database: &dbName,
				IsSecure: false,
			}

			db := &databases.Database{
				ID:         uuid.New(),
				Type:       databases.DatabaseTypeClickHouse,
				Name:       "Test Connection",
				ClickHouse: chDb,
			}

			err = db.TestConnection(logger.GetLogger())
			assert.NoError(t, err, "Should successfully connect to ClickHouse %s", tc.version)
		})
	}
}

// Test_ClickHouseConnection_WrongPassword tests connection failures with wrong password
func Test_ClickHouseConnection_WrongPassword(t *testing.T) {
	env := config.GetEnv()
	portInt, err := strconv.Atoi(env.TestClickHouse22_3Port)
	assert.NoError(t, err)

	dbName := "testdb"
	chDb := &chtypes.ClickHouseDatabase{
		ID:       uuid.New(),
		Version:  tools.ClickHouseVersion22_3,
		Host:     "localhost",
		Port:     portInt,
		Username: "testuser",
		Password: "wrongpassword",
		Database: &dbName,
		IsSecure: false,
	}

	db := &databases.Database{
		ID:         uuid.New(),
		Type:       databases.DatabaseTypeClickHouse,
		Name:       "Test Wrong Password",
		ClickHouse: chDb,
	}

	err = db.TestConnection(logger.GetLogger())
	assert.Error(t, err, "Should fail with wrong password")
}

// Test_ClickHouseConnection_WrongHost tests connection failures with wrong host
func Test_ClickHouseConnection_WrongHost(t *testing.T) {
	dbName := "testdb"
	chDb := &chtypes.ClickHouseDatabase{
		ID:       uuid.New(),
		Version:  tools.ClickHouseVersion22_3,
		Host:     "nonexistenthost.local",
		Port:     9000,
		Username: "testuser",
		Password: "testpassword",
		Database: &dbName,
		IsSecure: false,
	}

	db := &databases.Database{
		ID:         uuid.New(),
		Type:       databases.DatabaseTypeClickHouse,
		Name:       "Test Wrong Host",
		ClickHouse: chDb,
	}

	err := db.TestConnection(logger.GetLogger())
	assert.Error(t, err, "Should fail with wrong host")
}

// Test_ClickHouseConnection_WrongPort tests connection failures with wrong port
func Test_ClickHouseConnection_WrongPort(t *testing.T) {
	dbName := "testdb"
	chDb := &chtypes.ClickHouseDatabase{
		ID:       uuid.New(),
		Version:  tools.ClickHouseVersion22_3,
		Host:     "localhost",
		Port:     9999, // Wrong port
		Username: "testuser",
		Password: "testpassword",
		Database: &dbName,
		IsSecure: false,
	}

	db := &databases.Database{
		ID:         uuid.New(),
		Type:       databases.DatabaseTypeClickHouse,
		Name:       "Test Wrong Port",
		ClickHouse: chDb,
	}

	err := db.TestConnection(logger.GetLogger())
	assert.Error(t, err, "Should fail with wrong port")
}

// Test_ClickHouseConnection_WrongVersion tests version detection
func Test_ClickHouseConnection_WrongVersion(t *testing.T) {
	env := config.GetEnv()
	portInt, err := strconv.Atoi(env.TestClickHouse22_3Port)
	assert.NoError(t, err)

	dbName := "testdb"
	// Connect to 22.3 but claim it's 24.3
	chDb := &chtypes.ClickHouseDatabase{
		ID:       uuid.New(),
		Version:  tools.ClickHouseVersion24_3, // Wrong version
		Host:     "localhost",
		Port:     portInt,
		Username: "testuser",
		Password: "testpassword",
		Database: &dbName,
		IsSecure: false,
	}

	db := &databases.Database{
		ID:         uuid.New(),
		Type:       databases.DatabaseTypeClickHouse,
		Name:       "Test Wrong Version",
		ClickHouse: chDb,
	}

	err = db.TestConnection(logger.GetLogger())
	assert.Error(t, err, "Should fail with wrong version")
	assert.Contains(t, err.Error(), "you specified wrong version", "Error should mention version mismatch")
}

// Test_ClickHouseConnection_NonExistentDatabase tests connection to non-existent database
func Test_ClickHouseConnection_NonExistentDatabase(t *testing.T) {
	env := config.GetEnv()
	portInt, err := strconv.Atoi(env.TestClickHouse22_3Port)
	assert.NoError(t, err)

	dbName := "nonexistentdb"
	chDb := &chtypes.ClickHouseDatabase{
		ID:       uuid.New(),
		Version:  tools.ClickHouseVersion22_3,
		Host:     "localhost",
		Port:     portInt,
		Username: "testuser",
		Password: "testpassword",
		Database: &dbName,
		IsSecure: false,
	}

	db := &databases.Database{
		ID:         uuid.New(),
		Type:       databases.DatabaseTypeClickHouse,
		Name:       "Test Non-Existent DB",
		ClickHouse: chDb,
	}

	err = db.TestConnection(logger.GetLogger())
	assert.Error(t, err, "Should fail with non-existent database")
}

// Test_ClickHouseConnection_Validation tests database validation
func Test_ClickHouseConnection_Validation(t *testing.T) {
	t.Run("Missing host", func(t *testing.T) {
		dbName := "testdb"
		chDb := &chtypes.ClickHouseDatabase{
			ID:       uuid.New(),
			Version:  tools.ClickHouseVersion22_3,
			Host:     "", // Missing
			Port:     9000,
			Username: "testuser",
			Password: "testpassword",
			Database: &dbName,
			IsSecure: false,
		}

		err := chDb.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "host is required")
	})

	t.Run("Missing port", func(t *testing.T) {
		dbName := "testdb"
		chDb := &chtypes.ClickHouseDatabase{
			ID:       uuid.New(),
			Version:  tools.ClickHouseVersion22_3,
			Host:     "localhost",
			Port:     0, // Missing
			Username: "testuser",
			Password: "testpassword",
			Database: &dbName,
			IsSecure: false,
		}

		err := chDb.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "port is required")
	})

	t.Run("Missing username", func(t *testing.T) {
		dbName := "testdb"
		chDb := &chtypes.ClickHouseDatabase{
			ID:       uuid.New(),
			Version:  tools.ClickHouseVersion22_3,
			Host:     "localhost",
			Port:     9000,
			Username: "", // Missing
			Password: "testpassword",
			Database: &dbName,
			IsSecure: false,
		}

		err := chDb.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "username is required")
	})

	t.Run("Missing password", func(t *testing.T) {
		dbName := "testdb"
		chDb := &chtypes.ClickHouseDatabase{
			ID:       uuid.New(),
			Version:  tools.ClickHouseVersion22_3,
			Host:     "localhost",
			Port:     9000,
			Username: "testuser",
			Password: "", // Missing
			Database: &dbName,
			IsSecure: false,
		}

		err := chDb.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "password is required")
	})

	t.Run("Missing version", func(t *testing.T) {
		dbName := "testdb"
		chDb := &chtypes.ClickHouseDatabase{
			ID:       uuid.New(),
			Version:  "", // Missing
			Host:     "localhost",
			Port:     9000,
			Username: "testuser",
			Password: "testpassword",
			Database: &dbName,
			IsSecure: false,
		}

		err := chDb.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "version is required")
	})
}

// Test_ClickHouseConnection_BasicOperations tests basic operations on ClickHouse
func Test_ClickHouseConnection_BasicOperations(t *testing.T) {
	env := config.GetEnv()
	portInt, err := strconv.Atoi(env.TestClickHouse22_3Port)
	assert.NoError(t, err)

	dbName := "testdb"

	// Connect to ClickHouse
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("localhost:%d", portInt)},
		Auth: clickhouse.Auth{
			Database: dbName,
			Username: "testuser",
			Password: "testpassword",
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout:      10 * time.Second,
		MaxOpenConns:     5,
		MaxIdleConns:     2,
		ConnMaxLifetime:  time.Hour,
		ConnOpenStrategy: clickhouse.ConnOpenInOrder,
	})
	assert.NoError(t, err)
	defer conn.Close()

	ctx := context.Background()

	// Test ping
	err = conn.Ping(ctx)
	assert.NoError(t, err, "Should be able to ping ClickHouse")

	// Test query version
	var version string
	err = conn.QueryRow(ctx, "SELECT version()").Scan(&version)
	assert.NoError(t, err, "Should be able to query version")
	assert.NotEmpty(t, version, "Version should not be empty")

	// Test create table
	err = conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS test_operations (
			id UInt32,
			name String
		) ENGINE = MergeTree()
		ORDER BY id
	`)
	assert.NoError(t, err, "Should be able to create table")

	// Test insert data
	err = conn.Exec(ctx, "INSERT INTO test_operations (id, name) VALUES (?, ?)", 1, "test")
	assert.NoError(t, err, "Should be able to insert data")

	// Test select data
	var id uint32
	var name string
	err = conn.QueryRow(ctx, "SELECT id, name FROM test_operations WHERE id = ?", 1).Scan(&id, &name)
	assert.NoError(t, err, "Should be able to select data")
	assert.Equal(t, uint32(1), id)
	assert.Equal(t, "test", name)

	// Test drop table
	err = conn.Exec(ctx, "DROP TABLE IF EXISTS test_operations")
	assert.NoError(t, err, "Should be able to drop table")
}

// Test_ClickHouseConnection_SecureConnection tests secure connection handling
func Test_ClickHouseConnection_SecureConnection(t *testing.T) {
	// This test verifies that the secure connection flag is handled correctly
	// Note: This will fail to connect since test containers don't have TLS,
	// but it tests that the flag is properly processed
	env := config.GetEnv()
	portInt, err := strconv.Atoi(env.TestClickHouse22_3Port)
	assert.NoError(t, err)

	dbName := "testdb"
	chDb := &chtypes.ClickHouseDatabase{
		ID:       uuid.New(),
		Version:  tools.ClickHouseVersion22_3,
		Host:     "localhost",
		Port:     portInt,
		Username: "testuser",
		Password: "testpassword",
		Database: &dbName,
		IsSecure: true, // Enable secure connection
	}

	db := &databases.Database{
		ID:         uuid.New(),
		Type:       databases.DatabaseTypeClickHouse,
		Name:       "Test Secure Connection",
		ClickHouse: chDb,
	}

	err = db.TestConnection(logger.GetLogger())
	// We expect this to fail since test containers don't have TLS configured
	assert.Error(t, err, "Should fail to connect with TLS to non-TLS server")
}
