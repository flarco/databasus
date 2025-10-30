package databases

type DatabaseType string

const (
	DatabaseTypePostgres   DatabaseType = "POSTGRES"
	DatabaseTypeClickHouse DatabaseType = "CLICKHOUSE"
)

type HealthStatus string

const (
	HealthStatusAvailable   HealthStatus = "AVAILABLE"
	HealthStatusUnavailable HealthStatus = "UNAVAILABLE"
)
