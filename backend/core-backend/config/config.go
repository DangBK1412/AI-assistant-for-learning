package config

import (
	"log"
	"os"
)

type Config struct {
	AiServiceURL string
	InternalKey  string
	Port         string
}

func Load() *Config {
	cfg := &Config{
		AiServiceURL: getEnv("AI_SERVICE_URL", "http://ai-service:8000"),
		InternalKey:  mustGetEnv("AI_INTERNAL_SERVICE_KEY"),
		Port:         getEnv("PORT", "8080"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func mustGetEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("%s is not set", key)
	}
	return val
}
