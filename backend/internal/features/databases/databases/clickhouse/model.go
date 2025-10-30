package clickhouse

import (
	"context"
	"crypto/tls"
	"databasus-backend/internal/util/tools"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/uuid"
)

type ClickHouseDatabase struct {
	ID uuid.UUID `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`

	DatabaseID *uuid.UUID `json:"databaseId" gorm:"type:uuid;column:database_id"`
	RestoreID  *uuid.UUID `json:"restoreId"  gorm:"type:uuid;column:restore_id"`

	Version tools.ClickHouseVersion `json:"version" gorm:"type:text;not null"`

	// connection data
	Host     string  `json:"host"     gorm:"type:text;not null"`
	Port     int     `json:"port"     gorm:"type:int;not null"`
	Username string  `json:"username" gorm:"type:text;not null"`
	Password string  `json:"password" gorm:"type:text;not null"`
	Database *string `json:"database" gorm:"type:text"`
	IsSecure bool    `json:"isSecure" gorm:"type:boolean;default:false"`
}

func (c *ClickHouseDatabase) TableName() string {
	return "clickhouse_databases"
}

func (c *ClickHouseDatabase) Validate() error {
	if c.Version == "" {
		return errors.New("version is required")
	}

	if c.Host == "" {
		return errors.New("host is required")
	}

	if c.Port == 0 {
		return errors.New("port is required")
	}

	if c.Username == "" {
		return errors.New("username is required")
	}

	if c.Password == "" {
		return errors.New("password is required")
	}

	return nil
}

func (c *ClickHouseDatabase) TestConnection(logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	return testClickHouseConnection(logger, ctx, c)
}

// testClickHouseConnection tests connection to ClickHouse database
func testClickHouseConnection(
	logger *slog.Logger,
	ctx context.Context,
	chDb *ClickHouseDatabase,
) error {
	// For single database backup, we need to connect to the specific database
	if chDb.Database == nil || *chDb.Database == "" {
		return errors.New("database name is required for ClickHouse backup")
	}

	// Build connection options
	connOpts := buildConnectionOptions(chDb)

	// Test connection
	conn, err := clickhouse.Open(connOpts)
	if err != nil {
		return fmt.Errorf("failed to connect to ClickHouse database '%s': %w", *chDb.Database, err)
	}
	defer conn.Close()

	// Ping to verify connection
	if err := conn.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping ClickHouse database '%s': %w", *chDb.Database, err)
	}

	// Check version after successful connection
	if err := verifyClickHouseVersion(ctx, conn, chDb.Version); err != nil {
		return err
	}

	// Test if we can perform basic operations
	if err := testBasicOperations(ctx, conn, *chDb.Database); err != nil {
		return fmt.Errorf(
			"basic operations test failed for database '%s': %w",
			*chDb.Database,
			err,
		)
	}

	return nil
}

// buildConnectionOptions builds ClickHouse connection options
func buildConnectionOptions(c *ClickHouseDatabase) *clickhouse.Options {
	protocol := clickhouse.Native
	if c.IsSecure {
		protocol = clickhouse.Native
	}

	opts := &clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", c.Host, c.Port)},
		Auth: clickhouse.Auth{
			Database: *c.Database,
			Username: c.Username,
			Password: c.Password,
		},
		Protocol: protocol,
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout:      10 * time.Second,
		MaxOpenConns:     5,
		MaxIdleConns:     2,
		ConnMaxLifetime:  time.Hour,
		ConnOpenStrategy: clickhouse.ConnOpenInOrder,
	}

	// Configure TLS if secure connection is enabled
	if c.IsSecure {
		opts.TLS = &tls.Config{
			InsecureSkipVerify: false,
		}
	}

	return opts
}

// verifyClickHouseVersion checks if the actual database version matches the specified version
func verifyClickHouseVersion(
	ctx context.Context,
	conn clickhouse.Conn,
	expectedVersion tools.ClickHouseVersion,
) error {
	var versionStr string
	err := conn.QueryRow(ctx, "SELECT version()").Scan(&versionStr)
	if err != nil {
		return fmt.Errorf("failed to query ClickHouse version: %w", err)
	}

	// Parse version from string like "23.8.2.7" -> "23.8"
	re := regexp.MustCompile(`^(\d+)\.(\d+)`)
	matches := re.FindStringSubmatch(versionStr)
	if len(matches) < 3 {
		return fmt.Errorf("could not parse version from: %s", versionStr)
	}

	// Convert to major.minor format
	actualVersionStr := fmt.Sprintf("%s.%s", matches[1], matches[2])
	actualVersion := tools.GetClickHouseVersionEnum(actualVersionStr)

	if actualVersion != expectedVersion {
		return fmt.Errorf(
			"you specified wrong version. Real version is %s, but you specified %s",
			actualVersion,
			expectedVersion,
		)
	}

	return nil
}

// testBasicOperations tests basic operations that backup tools need
func testBasicOperations(ctx context.Context, conn clickhouse.Conn, dbName string) error {
	// Test if we can read from system tables (needed for backup)
	var count uint64
	err := conn.QueryRow(ctx, "SELECT count() FROM system.tables WHERE database = ?", dbName).Scan(&count)
	if err != nil {
		return fmt.Errorf("cannot query system tables: %w", err)
	}

	// Test if database exists
	var exists uint8
	err = conn.QueryRow(ctx, "SELECT 1 FROM system.databases WHERE name = ?", dbName).Scan(&exists)
	if err != nil {
		return fmt.Errorf("database '%s' does not exist or is not accessible: %w", dbName, err)
	}

	return nil
}
