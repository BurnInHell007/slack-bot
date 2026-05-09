package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	SlackSocketToken string
	SlackBotToken    string
	SlackChannel     string
	KafkaBrokers     string
	KafkaTopic       string
	KafkaGroupID     string
	AnalyzeEndpoint  string
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		SlackSocketToken: os.Getenv("SLACK_SOCKET_TOKEN"),
		SlackBotToken:    os.Getenv("SLACK_BOT_TOKEN"),
		SlackChannel:     getEnv("SLACK_CHANNEL", ""),
		KafkaBrokers:     getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:       getEnv("KAFKA_TOPIC", "analyze-requests"),
		KafkaGroupID:     getEnv("KAFKA_GROUP_ID", "slack-analyzer"),
		AnalyzeEndpoint:  getEnv("ANALYZE_ENDPOINT", "http://localhost:8000/analyze"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
