package handler

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"suan-service-iot/internal/application/usecase"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type TelemetryPayload struct {
	Temperature float64 `json:"temperature"`
	Moisture    float64 `json:"moisture"`
}

type MQTTTelemetryHandler struct {
	saveTelemetryUC *usecase.SaveTelemetryUseCase
}

func NewMQTTTelemetryHandler(saveTelemetryUC *usecase.SaveTelemetryUseCase) *MQTTTelemetryHandler {
	return &MQTTTelemetryHandler{
		saveTelemetryUC: saveTelemetryUC,
	}
}

func (h *MQTTTelemetryHandler) HandleMQTTMessage(client paho.Client, msg paho.Message) {
	topic := msg.Topic()
	log.Printf("Received message on topic: %s", topic)

	// Extract batchID from "suan/compost/batch-001/telemetry"
	batchID := "unknown_batch"
	topicParts := strings.Split(topic, "/")
	if len(topicParts) >= 4 {
		batchID = topicParts[2]
	}

	var payload TelemetryPayload
	err := json.Unmarshal(msg.Payload(), &payload)
	if err != nil {
		log.Printf("Error parsing MQTT payload: %v", err)
		return
	}

	ctx := context.Background()
	err = h.saveTelemetryUC.Execute(ctx, batchID, payload.Temperature, payload.Moisture)
	if err != nil {
		log.Printf("Error saving telemetry: %v", err)
	} else {
		log.Printf("Successfully saved telemetry for %s: T=%.2f, M=%.2f", batchID, payload.Temperature, payload.Moisture)
	}
}
