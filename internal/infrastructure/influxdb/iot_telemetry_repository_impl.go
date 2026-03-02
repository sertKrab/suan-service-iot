package influxdb

import (
	"context"
	"fmt"
	"time"

	"suan-service-iot/internal/domain/entity"
	"suan-service-iot/internal/domain/repository"

	client "github.com/influxdata/influxdb1-client/v2"
)

type IoTTelemetryRepositoryImpl struct {
	cli client.Client
	db  string
}

func NewIoTTelemetryRepository(url, username, password, db string) (repository.IoTTelemetryRepository, error) {
	c, err := client.NewHTTPClient(client.HTTPConfig{
		Addr:     url,
		Username: username,
		Password: password,
	})
	if err != nil {
		return nil, fmt.Errorf("error creating InfluxDB client: %v", err)
	}

	// Attempt to create the database automatically
	q := client.NewQuery(fmt.Sprintf("CREATE DATABASE %s", db), "", "")
	if response, err := c.Query(q); err != nil || response.Error() != nil {
		fmt.Printf("Warning: failed to create DB or already exists. Continuing...\n")
	}

	return &IoTTelemetryRepositoryImpl{
		cli: c,
		db:  db,
	}, nil
}

func (r *IoTTelemetryRepositoryImpl) SaveTelemetry(ctx context.Context, telemetry *entity.CompostTelemetry) error {
	bp, err := client.NewBatchPoints(client.BatchPointsConfig{
		Database:  r.db,
		Precision: "s",
	})
	if err != nil {
		return err
	}

	tags := map[string]string{"batch_id": telemetry.BatchID}
	fields := map[string]interface{}{
		"temperature": telemetry.Temperature,
		"moisture":    telemetry.Moisture,
	}

	pt, err := client.NewPoint("compost_telemetry", tags, fields, time.Now())
	if err != nil {
		return err
	}
	bp.AddPoint(pt)

	return r.cli.Write(bp)
}
