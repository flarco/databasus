package backups_config

import (
	"databasus-backend/internal/features/databases"
	"databasus-backend/internal/features/storages"
	"databasus-backend/internal/features/users"
)

var backupConfigRepository = &BackupConfigRepository{}
var backupConfigService = &BackupConfigService{
	backupConfigRepository,
	databases.GetDatabaseService(),
	storages.GetStorageService(),
	nil,
}
var backupConfigController = &BackupConfigController{
	backupConfigService,
	users.GetUserService(),
}

func GetBackupConfigController() *BackupConfigController {
	return backupConfigController
}

func GetBackupConfigService() *BackupConfigService {
	return backupConfigService
}
