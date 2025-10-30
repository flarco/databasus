package healthcheck_attempt

import (
	"databasus-backend/internal/features/databases"
	users_models "databasus-backend/internal/features/users/models"
	"errors"
	"time"

	"github.com/google/uuid"
)

type HealthcheckAttemptService struct {
	healthcheckAttemptRepository *HealthcheckAttemptRepository
	databaseService              *databases.DatabaseService
}

func (s *HealthcheckAttemptService) GetAttemptsByDatabase(
	user users_models.User,
	databaseID uuid.UUID,
	afterDate time.Time,
) ([]*HealthcheckAttempt, error) {
	database, err := s.databaseService.GetDatabaseByID(databaseID)
	if err != nil {
		return nil, err
	}

	if database.UserID != user.ID {
		return nil, errors.New("forbidden")
	}

	return s.healthcheckAttemptRepository.FindByDatabaseIdOrderByCreatedAtDesc(
		databaseID,
		afterDate,
	)
}
