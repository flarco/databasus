package restores

import (
	"databasus-backend/internal/features/databases/databases/clickhouse"
	"databasus-backend/internal/features/databases/databases/postgresql"
)

type RestoreBackupRequest struct {
	PostgresqlDatabase *postgresql.PostgresqlDatabase `json:"postgresqlDatabase"`
	ClickHouseDatabase *clickhouse.ClickHouseDatabase `json:"clickhouseDatabase"`
}
