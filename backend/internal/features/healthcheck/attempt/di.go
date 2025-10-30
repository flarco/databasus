package healthcheck_attempt

import (
	"databasus-backend/internal/features/databases"
	healthcheck_config "databasus-backend/internal/features/healthcheck/config"
	"databasus-backend/internal/features/notifiers"
	"databasus-backend/internal/features/users"
	"databasus-backend/internal/util/logger"
)

var healthcheckAttemptRepository = &HealthcheckAttemptRepository{}
var healthcheckAttemptService = &HealthcheckAttemptService{
	healthcheckAttemptRepository,
	databases.GetDatabaseService(),
}

var checkPgHealthUseCase = &CheckPgHealthUseCase{
	healthcheckAttemptRepository,
	notifiers.GetNotifierService(),
	databases.GetDatabaseService(),
}

var healthcheckAttemptBackgroundService = &HealthcheckAttemptBackgroundService{
	healthcheck_config.GetHealthcheckConfigService(),
	checkPgHealthUseCase,
	logger.GetLogger(),
}
var healthcheckAttemptController = &HealthcheckAttemptController{
	healthcheckAttemptService,
	users.GetUserService(),
}

func GetHealthcheckAttemptService() *HealthcheckAttemptService {
	return healthcheckAttemptService
}

func GetHealthcheckAttemptBackgroundService() *HealthcheckAttemptBackgroundService {
	return healthcheckAttemptBackgroundService
}

func GetHealthcheckAttemptController() *HealthcheckAttemptController {
	return healthcheckAttemptController
}
