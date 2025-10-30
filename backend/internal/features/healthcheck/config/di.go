package healthcheck_config

import (
	"databasus-backend/internal/features/databases"
	"databasus-backend/internal/features/users"
	"databasus-backend/internal/util/logger"
)

var healthcheckConfigRepository = &HealthcheckConfigRepository{}
var healthcheckConfigService = &HealthcheckConfigService{
	databases.GetDatabaseService(),
	healthcheckConfigRepository,
	logger.GetLogger(),
}
var healthcheckConfigController = &HealthcheckConfigController{
	healthcheckConfigService,
	users.GetUserService(),
}

func GetHealthcheckConfigService() *HealthcheckConfigService {
	return healthcheckConfigService
}

func GetHealthcheckConfigController() *HealthcheckConfigController {
	return healthcheckConfigController
}

func SetupDependencies() {
	databases.
		GetDatabaseService().
		AddDbCreationListener(healthcheckConfigService)
}
