package entity

import "time"

type CompostTelemetry struct {
	BatchID     string    `json:"batch_id"`
	Temperature float64   `json:"temperature"`
	Moisture    float64   `json:"moisture"`
	Timestamp   time.Time `json:"timestamp"`
}
