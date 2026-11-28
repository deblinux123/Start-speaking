package config

import (
	"os"
	"strconv"
)

type Config struct {
	JWtToken         string
	OllamaURL        string
	OllamaModel      string
	OllamaNumCTX     int
	OllamaTimeoutSec int
	MaxToken         int
	Temprature       float64
	MemoryMaxMessage int
	RedisAddr        string
}

func Load() Config {
	return Config{
		JWtToken:         getString("JWT_SECRET", "SECRET_TOKEN_KEY_12345678KMLJK"),
		OllamaURL:        getString("OLLAMA_URL", "http://localhost:11434"),
		OllamaModel:      getString("OLLAMA_MODEL", "qwen2.5:7b"),
		OllamaNumCTX:     getInt("OLLAMA_NUM_CTX", 4096),
		OllamaTimeoutSec: getInt("OLLAMA_TIMEOUT_SECONDS", 120),
		MaxToken:         getInt("OLLAMA_MAX_TOKENS", 400),
		Temprature:       getFloat("OLLAMA_TEMPERATURE", 0.7),
		MemoryMaxMessage: getInt("MEMORY_MAX_MESSAGES", 12),
		RedisAddr:        getString("REDIS_ADDR", "localhost:6380"),
	}

}

func getString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}

	return fallback
}

func getInt(key string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(key))

	if err != nil {
		return fallback
	}

	return v
}

func getFloat(key string, fallback float64) float64 {
	v, err := strconv.ParseFloat(os.Getenv(key), 64)

	if err != nil {
		return fallback
	}

	return v
}
