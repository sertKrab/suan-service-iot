package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"suan-service-iot/internal/application/usecase"
	"suan-service-iot/internal/config"
	"suan-service-iot/internal/infrastructure/influxdb"
	"suan-service-iot/internal/infrastructure/mqtt"
	apiRouter "suan-service-iot/internal/interfaces/api/router"
	mqttHandler "suan-service-iot/internal/interfaces/messaging/handler"
)

func main() {
	// 1. Load Config
	cfg := config.LoadConfig()
	log.Printf("Starting suan-service-iot on port %s", cfg.Port)

	// 2. Initialize Repositories (Infrastructure)
	iotRepo, err := influxdb.NewIoTTelemetryRepository(cfg.InfluxDBURL, cfg.InfluxDBUser, cfg.InfluxDBPass, cfg.InfluxDBName)
	if err != nil {
		log.Fatalf("Failed to connect to InfluxDB: %v", err)
	}

	// 3. Initialize UseCases (Application)
	saveTelemetryUC := usecase.NewSaveTelemetryUseCase(iotRepo)

	// 4. Initialize Handlers (Interfaces)
	telemetryHandler := mqttHandler.NewMQTTTelemetryHandler(saveTelemetryUC)

	// 5. Initialize MQTT Client (Infrastructure)
	mqttClient, err := mqtt.NewClient(cfg.MQTTBroker, "suan-iot-dev-client")
	if err != nil {
		log.Fatalf("Failed to connect to MQTT broker: %v", err)
	}

	// Subscribe to topics
	mqttClient.Subscribe("suan/compost/+/telemetry", telemetryHandler.HandleMQTTMessage)

	// 5. Setup HTTP Server (Gin)
	if os.Getenv("GO_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	app := gin.Default()

	// CORS Setup
	app.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		MaxAge:          12 * time.Hour,
	}))

	router := apiRouter.NewAPIRouter()
	router.SetupRoutes(app)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: app,
	}

	// Start server in a goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Gin failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down service...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}
	log.Println("Server exiting")
}
