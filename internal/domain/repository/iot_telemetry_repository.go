package repository

import (
	"context"

	"suan-service-iot/internal/domain/entity"
)

type IoTTelemetryRepository interface {
	SaveTelemetry(ctx context.Context, telemetry *entity.CompostTelemetry) error
}
