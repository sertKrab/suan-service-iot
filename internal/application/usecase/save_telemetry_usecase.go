package usecase

import (
	"context"
	"time"

	"suan-service-iot/internal/domain/entity"
	"suan-service-iot/internal/domain/repository"
)

type SaveTelemetryUseCase struct {
	repo repository.IoTTelemetryRepository
}

func NewSaveTelemetryUseCase(repo repository.IoTTelemetryRepository) *SaveTelemetryUseCase {
	return &SaveTelemetryUseCase{
		repo: repo,
	}
}

func (uc *SaveTelemetryUseCase) Execute(ctx context.Context, batchID string, temp, moisture float64) error {
	telemetry := &entity.CompostTelemetry{
		BatchID:     batchID,
		Temperature: temp,
		Moisture:    moisture,
		Timestamp:   time.Now(),
	}
	return uc.repo.SaveTelemetry(ctx, telemetry)
}
