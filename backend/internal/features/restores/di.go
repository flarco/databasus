package restores

import (
	"databasus-backend/internal/features/backups/backups"
	backups_config "databasus-backend/internal/features/backups/config"
	"databasus-backend/internal/features/databases"
	"databasus-backend/internal/features/restores/usecases"
	"databasus-backend/internal/features/storages"
	"databasus-backend/internal/features/users"
	"databasus-backend/internal/util/logger"
)

var restoreRepository = &RestoreRepository{}
var restoreService = &RestoreService{
	backups.GetBackupService(),
	restoreRepository,
	storages.GetStorageService(),
	backups_config.GetBackupConfigService(),
	usecases.GetRestoreBackupUsecase(),
	databases.GetDatabaseService(),
	logger.GetLogger(),
}
var restoreController = &RestoreController{
	restoreService,
	users.GetUserService(),
}

var restoreBackgroundService = &RestoreBackgroundService{
	restoreRepository,
	logger.GetLogger(),
}

func GetRestoreController() *RestoreController {
	return restoreController
}

func GetRestoreBackgroundService() *RestoreBackgroundService {
	return restoreBackgroundService
}

func SetupDependencies() {
	backups.GetBackupService().AddBackupRemoveListener(restoreService)
}
