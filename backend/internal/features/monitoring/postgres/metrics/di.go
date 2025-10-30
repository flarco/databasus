package postgres_monitoring_metrics

import (
	"databasus-backend/internal/features/databases"
	"databasus-backend/internal/features/users"
)

var metricsRepository = &PostgresMonitoringMetricRepository{}
var metricsService = &PostgresMonitoringMetricService{
	metricsRepository,
	databases.GetDatabaseService(),
}
var metricsController = &PostgresMonitoringMetricsController{
	metricsService,
	users.GetUserService(),
}
var metricsBackgroundService = &PostgresMonitoringMetricsBackgroundService{
	metricsRepository,
}

func GetPostgresMonitoringMetricsController() *PostgresMonitoringMetricsController {
	return metricsController
}

func GetPostgresMonitoringMetricsService() *PostgresMonitoringMetricService {
	return metricsService
}

func GetPostgresMonitoringMetricsRepository() *PostgresMonitoringMetricRepository {
	return metricsRepository
}

func GetPostgresMonitoringMetricsBackgroundService() *PostgresMonitoringMetricsBackgroundService {
	return metricsBackgroundService
}
