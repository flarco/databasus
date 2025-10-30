package usecases

import (
	usecases_clickhouse "databasus-backend/internal/features/backups/backups/usecases/clickhouse"
	usecases_postgresql "databasus-backend/internal/features/backups/backups/usecases/postgresql"
)

var createBackupUsecase = &CreateBackupUsecase{
	usecases_postgresql.GetCreatePostgresqlBackupUsecase(),
	usecases_clickhouse.GetCreateClickHouseBackupUsecase(),
}

func GetCreateBackupUsecase() *CreateBackupUsecase {
	return createBackupUsecase
}
