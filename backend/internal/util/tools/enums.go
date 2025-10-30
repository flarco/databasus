package tools

import (
	"fmt"
	"strconv"
)

type PostgresqlExtension string

const (
	// needed for queries monitoring
	PostgresqlExtensionPgStatMonitor PostgresqlExtension = "pg_stat_statements"
)

type PostgresqlVersion string

const (
	PostgresqlVersion13 PostgresqlVersion = "13"
	PostgresqlVersion14 PostgresqlVersion = "14"
	PostgresqlVersion15 PostgresqlVersion = "15"
	PostgresqlVersion16 PostgresqlVersion = "16"
	PostgresqlVersion17 PostgresqlVersion = "17"
	PostgresqlVersion18 PostgresqlVersion = "18"
)

type PostgresqlExecutable string

const (
	PostgresqlExecutablePgDump PostgresqlExecutable = "pg_dump"
	PostgresqlExecutablePsql   PostgresqlExecutable = "psql"
)

func GetPostgresqlVersionEnum(version string) PostgresqlVersion {
	switch version {
	case "13":
		return PostgresqlVersion13
	case "14":
		return PostgresqlVersion14
	case "15":
		return PostgresqlVersion15
	case "16":
		return PostgresqlVersion16
	case "17":
		return PostgresqlVersion17
	case "18":
		return PostgresqlVersion18
	default:
		panic(fmt.Sprintf("invalid postgresql version: %s", version))
	}
}

func IsBackupDbVersionHigherThanRestoreDbVersion(
	backupDbVersion, restoreDbVersion PostgresqlVersion,
) bool {
	backupDbVersionInt, err := strconv.Atoi(string(backupDbVersion))
	if err != nil {
		return false
	}

	restoreDbVersionInt, err := strconv.Atoi(string(restoreDbVersion))
	if err != nil {
		return false
	}

	return backupDbVersionInt > restoreDbVersionInt
}

// ClickHouse types
type ClickHouseVersion string

const (
	ClickHouseVersion22_3 ClickHouseVersion = "22.3"
	ClickHouseVersion22_8 ClickHouseVersion = "22.8"
	ClickHouseVersion23_3 ClickHouseVersion = "23.3"
	ClickHouseVersion23_8 ClickHouseVersion = "23.8"
	ClickHouseVersion24_3 ClickHouseVersion = "24.3"
)

type ClickHouseExecutable string

const (
	ClickHouseExecutableClient ClickHouseExecutable = "clickhouse-client"
)

func GetClickHouseVersionEnum(version string) ClickHouseVersion {
	switch version {
	case "22.3":
		return ClickHouseVersion22_3
	case "22.8":
		return ClickHouseVersion22_8
	case "23.3":
		return ClickHouseVersion23_3
	case "23.8":
		return ClickHouseVersion23_8
	case "24.3":
		return ClickHouseVersion24_3
	default:
		panic(fmt.Sprintf("invalid clickhouse version: %s", version))
	}
}

func IsBackupClickHouseVersionHigherThanRestoreVersion(
	backupDbVersion, restoreDbVersion ClickHouseVersion,
) bool {
	// Parse version strings like "22.3" -> major=22, minor=3
	backupMajor, backupMinor := parseClickHouseVersion(string(backupDbVersion))
	restoreMajor, restoreMinor := parseClickHouseVersion(string(restoreDbVersion))

	if backupMajor > restoreMajor {
		return true
	}
	if backupMajor == restoreMajor && backupMinor > restoreMinor {
		return true
	}
	return false
}

func parseClickHouseVersion(version string) (major, minor int) {
	var err error
	n, _ := fmt.Sscanf(version, "%d.%d", &major, &minor)
	if n != 2 || err != nil {
		panic(fmt.Sprintf("invalid clickhouse version format: %s", version))
	}
	return major, minor
}
