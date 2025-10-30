package tests

import (
	"context"
	"databasus-backend/internal/config"
	"databasus-backend/internal/features/backups/backups"
	usecases_clickhouse_backup "databasus-backend/internal/features/backups/backups/usecases/clickhouse"
	backups_config "databasus-backend/internal/features/backups/config"
	"databasus-backend/internal/features/databases"
	chtypes "databasus-backend/internal/features/databases/databases/clickhouse"
	"databasus-backend/internal/features/intervals"
	"databasus-backend/internal/features/restores/models"
	usecases_clickhouse_restore "databasus-backend/internal/features/restores/usecases/clickhouse"
	"databasus-backend/internal/features/storages"
	local_storage "databasus-backend/internal/features/storages/models/local"
	"databasus-backend/internal/util/period"
	"databasus-backend/internal/util/tools"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const createAndFillClickHouseTableQuery = `
CREATE TABLE IF NOT EXISTS test_data (
    id UInt32,
    name String,
    value Int32,
    created_at DateTime
) ENGINE = MergeTree()
ORDER BY id;

TRUNCATE TABLE IF EXISTS test_data;

INSERT INTO test_data (id, name, value, created_at) VALUES
    (1, 'test1', 100, now()),
    (2, 'test2', 200, now()),
    (3, 'test3', 300, now());
`

type ClickHouseContainer struct {
	Host     string
	Port     int
	Username string
	Password string
	Database string
	Version  string
	Conn     clickhouse.Conn
}

type ClickHouseTestDataItem struct {
	ID        uint32    `ch:"id"`
	Name      string    `ch:"name"`
	Value     int32     `ch:"value"`
	CreatedAt time.Time `ch:"created_at"`
}

// Main test functions for each ClickHouse version
func Test_BackupAndRestoreClickHouse_RestoreIsSuccessful(t *testing.T) {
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
		tc := tc // capture loop variable
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel() // Enable parallel execution
			testClickHouseBackupRestoreForVersion(t, tc.version, tc.port)
		})
	}
}

// Run a test for a specific ClickHouse version
func testClickHouseBackupRestoreForVersion(t *testing.T, chVersion string, port string) {
	// Connect to pre-configured ClickHouse container
	container, err := connectToClickHouseContainer(chVersion, port)
	assert.NoError(t, err)
	defer func() {
		if container.Conn != nil {
			container.Conn.Close()
		}
	}()

	ctx := context.Background()

	// Create test data
	err = container.Conn.Exec(ctx, createAndFillClickHouseTableQuery)
	assert.NoError(t, err)

	// Verify data was created
	var count uint64
	err = container.Conn.QueryRow(ctx, "SELECT count() FROM test_data").Scan(&count)
	assert.NoError(t, err)
	assert.Equal(t, uint64(3), count, "Should have 3 rows in test_data table")

	// Prepare data for backup
	backupID := uuid.New()
	chVersionEnum := tools.GetClickHouseVersionEnum(chVersion)

	backupDb := &databases.Database{
		ID:   uuid.New(),
		Type: databases.DatabaseTypeClickHouse,
		Name: "Test ClickHouse Database",
		ClickHouse: &chtypes.ClickHouseDatabase{
			Version:  chVersionEnum,
			Host:     container.Host,
			Port:     container.Port,
			Username: container.Username,
			Password: container.Password,
			Database: &container.Database,
			IsSecure: false,
		},
	}

	storageID := uuid.New()
	backupConfig := &backups_config.BackupConfig{
		DatabaseID:       backupDb.ID,
		IsBackupsEnabled: true,
		StorePeriod:      period.PeriodDay,
		BackupInterval:   &intervals.Interval{Interval: intervals.IntervalDaily},
		StorageID:        &storageID,
		CpuCount:         1,
	}

	storage := &storages.Storage{
		UserID:       uuid.New(),
		Type:         storages.StorageTypeLocal,
		Name:         "Test Storage",
		LocalStorage: &local_storage.LocalStorage{},
	}

	// Make backup
	progressTracker := func(completedMBs float64) {}
	err = usecases_clickhouse_backup.GetCreateClickHouseBackupUsecase().Execute(
		backupID,
		backupConfig,
		backupDb,
		storage,
		progressTracker,
	)
	assert.NoError(t, err)

	// Create new database for restore
	newDBName := "restoreddb"
	err = container.Conn.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", newDBName))
	assert.NoError(t, err)

	err = container.Conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", newDBName))
	assert.NoError(t, err)

	// Connect to the new database
	newContainer, err := connectToClickHouseDatabase(container.Host, container.Port, container.Username, container.Password, newDBName, chVersion)
	assert.NoError(t, err)
	defer func() {
		if newContainer.Conn != nil {
			newContainer.Conn.Close()
		}
	}()

	// Setup data for restore
	completedBackup := &backups.Backup{
		ID:         backupID,
		DatabaseID: backupDb.ID,
		StorageID:  storage.ID,
		Status:     backups.BackupStatusCompleted,
		CreatedAt:  time.Now().UTC(),
		Storage:    storage,
		Database:   backupDb,
	}

	restoreID := uuid.New()
	restore := models.Restore{
		ID:     restoreID,
		Backup: completedBackup,
		ClickHouse: &chtypes.ClickHouseDatabase{
			Version:  chVersionEnum,
			Host:     container.Host,
			Port:     container.Port,
			Username: container.Username,
			Password: container.Password,
			Database: &newDBName,
			IsSecure: false,
		},
	}

	// Restore the backup
	restoreBackupUC := usecases_clickhouse_restore.GetRestoreClickHouseBackupUsecase()
	err = restoreBackupUC.Execute(backupConfig, restore, completedBackup, storage)
	assert.NoError(t, err)

	// Verify restored table exists
	var tableExists uint8
	err = newContainer.Conn.QueryRow(
		ctx,
		"SELECT 1 FROM system.tables WHERE database = ? AND name = ?",
		newDBName,
		"test_data",
	).Scan(&tableExists)
	assert.NoError(t, err)
	assert.Equal(t, uint8(1), tableExists, "Table 'test_data' should exist in restored database")

	// Verify data integrity
	verifyClickHouseDataIntegrity(t, container.Conn, newContainer.Conn, container.Database, newDBName)

	// Clean up the backup file after the test
	err = os.Remove(filepath.Join(config.GetEnv().DataFolder, backupID.String()))
	if err != nil {
		t.Logf("Warning: Failed to delete backup file: %v", err)
	}

	// Clean up the restored database
	err = container.Conn.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", newDBName))
	if err != nil {
		t.Logf("Warning: Failed to drop restored database: %v", err)
	}
}

// verifyClickHouseDataIntegrity compares data in the original and restored databases
func verifyClickHouseDataIntegrity(t *testing.T, originalConn clickhouse.Conn, restoredConn clickhouse.Conn, originalDB, restoredDB string) {
	ctx := context.Background()

	var originalData []ClickHouseTestDataItem
	var restoredData []ClickHouseTestDataItem

	// Query original database
	rows, err := originalConn.Query(ctx, fmt.Sprintf("SELECT id, name, value, created_at FROM %s.test_data ORDER BY id", originalDB))
	assert.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var item ClickHouseTestDataItem
		err := rows.Scan(&item.ID, &item.Name, &item.Value, &item.CreatedAt)
		assert.NoError(t, err)
		originalData = append(originalData, item)
	}
	assert.NoError(t, rows.Err())

	// Query restored database
	rows, err = restoredConn.Query(ctx, fmt.Sprintf("SELECT id, name, value, created_at FROM %s.test_data ORDER BY id", restoredDB))
	assert.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var item ClickHouseTestDataItem
		err := rows.Scan(&item.ID, &item.Name, &item.Value, &item.CreatedAt)
		assert.NoError(t, err)
		restoredData = append(restoredData, item)
	}
	assert.NoError(t, rows.Err())

	assert.Equal(t, len(originalData), len(restoredData), "Should have same number of rows")

	// Only compare data if both slices have elements (to avoid panic)
	if len(originalData) > 0 && len(restoredData) > 0 {
		for i := range originalData {
			assert.Equal(t, originalData[i].ID, restoredData[i].ID, "ID should match")
			assert.Equal(t, originalData[i].Name, restoredData[i].Name, "Name should match")
			assert.Equal(t, originalData[i].Value, restoredData[i].Value, "Value should match")
			// Note: We don't compare CreatedAt because it may differ slightly due to now() function
		}
	}
}

func connectToClickHouseContainer(version string, port string) (*ClickHouseContainer, error) {
	dbName := "testdb"
	password := "testpassword"
	username := "testuser"
	host := "localhost"

	portInt, err := strconv.Atoi(port)
	if err != nil {
		return nil, fmt.Errorf("failed to parse port: %w", err)
	}

	return connectToClickHouseDatabase(host, portInt, username, password, dbName, version)
}

func connectToClickHouseDatabase(host string, port int, username, password, dbName, version string) (*ClickHouseContainer, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", host, port)},
		Auth: clickhouse.Auth{
			Database: dbName,
			Username: username,
			Password: password,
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
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping ClickHouse: %w", err)
	}

	return &ClickHouseContainer{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		Database: dbName,
		Version:  version,
		Conn:     conn,
	}, nil
}
