package usecases_clickhouse

import (
	"databasus-backend/internal/util/logger"
)

var restoreClickHouseBackupUsecase = &RestoreClickHouseBackupUsecase{
	logger.GetLogger(),
}

func GetRestoreClickHouseBackupUsecase() *RestoreClickHouseBackupUsecase {
	return restoreClickHouseBackupUsecase
}
