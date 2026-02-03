package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort          string
	DBConnectionString  string
	GoServiceURL        string
	LogLevel            string
	KafkaBootstrapServers string
	GRPCPort            string
}

var AppConfig *Config

func LoadConfig() {
	// Load .env file if it exists (for local development)
	_ = godotenv.Load()

	AppConfig = &Config{
		ServerPort:          getEnv("SERVER_PORT", "8081"),
		DBConnectionString:  getEnv("DB_CONNECTION_STRING", ""),
		GoServiceURL:        getEnv("GO_SERVICE_URL", "http://localhost:8081"),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
		KafkaBootstrapServers: getEnv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"),
		GRPCPort:            getEnv("GRPC_PORT", "9091"),
	}

	log.Printf("Configuration loaded - Server Port: %s", AppConfig.ServerPort)
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
