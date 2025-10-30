package usecases_clickhouse

import (
	"databasus-backend/internal/util/logger"
)

var createClickHouseBackupUsecase = &CreateClickHouseBackupUsecase{
	logger.GetLogger(),
}

func GetCreateClickHouseBackupUsecase() *CreateClickHouseBackupUsecase {
	return createClickHouseBackupUsecase
}
