package usecases

import (
	usecases_clickhouse "databasus-backend/internal/features/restores/usecases/clickhouse"
	usecases_postgresql "databasus-backend/internal/features/restores/usecases/postgresql"
)

var restoreBackupUsecase = &RestoreBackupUsecase{
	usecases_postgresql.GetRestorePostgresqlBackupUsecase(),
	usecases_clickhouse.GetRestoreClickHouseBackupUsecase(),
}

func GetRestoreBackupUsecase() *RestoreBackupUsecase {
	return restoreBackupUsecase
}
