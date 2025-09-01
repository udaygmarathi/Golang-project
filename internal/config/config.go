package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort      string
	PGDSN        string
	KafkaBrokers string
	KafkaTopic   string
	StatusStepMs int
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() Config {
	stepMs := 1000
	if v := os.Getenv("STATUS_STEP_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			stepMs = n
		}
	}
	return Config{
		AppPort:      getEnv("APP_PORT", "8080"),
		PGDSN:        getEnv("PG_DSN", "host=localhost user=orders password=orders dbname=orders port=5432 sslmode=disable TimeZone=UTC"),
		KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
		KafkaTopic:   getEnv("KAFKA_TOPIC", "orders.v1"),
		StatusStepMs: stepMs,
	}
}
