package usecases

import (
	"databasus-backend/internal/features/backups/backups"
	backups_config "databasus-backend/internal/features/backups/config"
	"databasus-backend/internal/features/databases"
	"databasus-backend/internal/features/restores/models"
	usecases_clickhouse "databasus-backend/internal/features/restores/usecases/clickhouse"
	usecases_postgresql "databasus-backend/internal/features/restores/usecases/postgresql"
	"databasus-backend/internal/features/storages"
	"errors"
)

type RestoreBackupUsecase struct {
	restorePostgresqlBackupUsecase *usecases_postgresql.RestorePostgresqlBackupUsecase
	restoreClickHouseBackupUsecase *usecases_clickhouse.RestoreClickHouseBackupUsecase
}

func (uc *RestoreBackupUsecase) Execute(
	backupConfig *backups_config.BackupConfig,
	restore models.Restore,
	backup *backups.Backup,
	storage *storages.Storage,
) error {
	if restore.Backup.Database.Type == databases.DatabaseTypePostgres {
		return uc.restorePostgresqlBackupUsecase.Execute(
			backupConfig,
			restore,
			backup,
			storage,
		)
	}

	if restore.Backup.Database.Type == databases.DatabaseTypeClickHouse {
		return uc.restoreClickHouseBackupUsecase.Execute(
			backupConfig,
			restore,
			backup,
			storage,
		)
	}

	return errors.New("database type not supported")
}
