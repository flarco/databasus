package usecases

import (
	usecases_clickhouse "databasus-backend/internal/features/backups/backups/usecases/clickhouse"
	usecases_postgresql "databasus-backend/internal/features/backups/backups/usecases/postgresql"
	backups_config "databasus-backend/internal/features/backups/config"
	"databasus-backend/internal/features/databases"
	"databasus-backend/internal/features/storages"
	"errors"

	"github.com/google/uuid"
)

type CreateBackupUsecase struct {
	CreatePostgresqlBackupUsecase *usecases_postgresql.CreatePostgresqlBackupUsecase
	CreateClickHouseBackupUsecase *usecases_clickhouse.CreateClickHouseBackupUsecase
}

// Execute creates a backup of the database and returns the backup size in MB
func (uc *CreateBackupUsecase) Execute(
	backupID uuid.UUID,
	backupConfig *backups_config.BackupConfig,
	database *databases.Database,
	storage *storages.Storage,
	backupProgressListener func(
		completedMBs float64,
	),
) error {
	if database.Type == databases.DatabaseTypePostgres {
		return uc.CreatePostgresqlBackupUsecase.Execute(
			backupID,
			backupConfig,
			database,
			storage,
			backupProgressListener,
		)
	}

	if database.Type == databases.DatabaseTypeClickHouse {
		return uc.CreateClickHouseBackupUsecase.Execute(
			backupID,
			backupConfig,
			database,
			storage,
			backupProgressListener,
		)
	}

	return errors.New("database type not supported")
}
