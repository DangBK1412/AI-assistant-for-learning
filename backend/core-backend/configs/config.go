package configs

import (
	"log"
	"os"

	"github.com/daulet/tokenizers"
	// CGO library - require C compiler and CGO-ENABLED=1
)

type Config struct {
	AiServiceURL string
	InternalKey  string
	Port         string
	AI           *AIConfig
	RedisURL     string
}

func Load() (*Config, error) {
	tokenizerPath := getEnv("TOKENIZER_PATH", "./configs/models-AI/qwen2.5-3b/tokenizer.json")

	tk, err := tokenizers.FromFile(tokenizerPath)
	if err != nil {
		log.Fatalf("KHÔNG THỂ NẠP TOKENIZER: %v", err) // Nếu lỗi ở đây, container sẽ sập ngay
	}

	cfg := &Config{
		AiServiceURL: getEnv("AI_SERVICE_URL", "http://ai-service:8000"),
		InternalKey:  mustGetEnv("AI_INTERNAL_SERVICE_KEY"),
		Port:         getEnv("PORT", "8080"),
		AI: &AIConfig{
			Tokenizer: tk,
			ModelPath: tokenizerPath,
		},
		RedisURL: getEnv("REDIS_URL", "redis://localhost:6379/0"),
	}
	return cfg, nil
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
