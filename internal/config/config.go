package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	MQTTBroker   string
	InfluxDBURL  string
	InfluxDBUser string
	InfluxDBPass string
	InfluxDBName string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		Port:         getEnv("PORT", "3005"),
		MQTTBroker:   getEnv("MQTT_BROKER_URL", "tcp://localhost:1883"),
		InfluxDBURL:  getEnv("INFLUXDB_URL", "http://localhost:8086"),
		InfluxDBUser: getEnv("INFLUXDB_USER", "admin"),
		InfluxDBPass: getEnv("INFLUXDB_PASSWORD", "admin123"),
		InfluxDBName: getEnv("INFLUXDB_DB", "suan_iot"),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}
