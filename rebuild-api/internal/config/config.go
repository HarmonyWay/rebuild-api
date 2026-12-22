package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const defaultLLMBaseURL = "https://api.moonshot.ai/v1"

// LLMConfig holds settings for the OpenAI-compatible LLM provider (Kimi by default).
type LLMConfig struct {
	BaseURL         string
	APIKey          string
	Model           string
	Timeout         time.Duration
	MaxRetries      int
	MaxOutputTokens int
	Temperature     float64
}

// Config is the root application configuration.
type Config struct {
	LLM LLMConfig
}

// Load reads configuration from the environment, optionally loading a local .env file first.
func Load() (Config, error) {
	_ = godotenv.Load()
	return loadFromEnv()
}

func loadFromEnv() (Config, error) {
	var cfg Config

	cfg.LLM.BaseURL = getEnv("LLM_BASE_URL", defaultLLMBaseURL)

	cfg.LLM.APIKey = os.Getenv("LLM_API_KEY")
	if cfg.LLM.APIKey == "" {
		return Config{}, fmt.Errorf("config: LLM_API_KEY is required")
	}

	cfg.LLM.Model = os.Getenv("LLM_MODEL")
	if cfg.LLM.Model == "" {
		return Config{}, fmt.Errorf("config: LLM_MODEL is required (use the current Kimi model ID from the Moonshot console)")
	}

	var err error
	if cfg.LLM.Timeout, err = getDuration("LLM_TIMEOUT", 60*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.LLM.MaxRetries, err = getInt("LLM_MAX_RETRIES", 1); err != nil {
		return Config{}, err
	}
	if cfg.LLM.MaxRetries < 0 {
		return Config{}, fmt.Errorf("config: LLM_MAX_RETRIES must be >= 0")
	}
	// Russian text is token-expensive (~1 token per 2-3 Cyrillic chars), and the
	// validator allows up to 6000 chars per details section: 4000 tokens truncates
	// long plans, so the default budget is 8000.
	if cfg.LLM.MaxOutputTokens, err = getInt("LLM_MAX_OUTPUT_TOKENS", 8000); err != nil {
		return Config{}, err
	}
	if cfg.LLM.MaxOutputTokens <= 0 {
		return Config{}, fmt.Errorf("config: LLM_MAX_OUTPUT_TOKENS must be > 0")
	}
	if cfg.LLM.Temperature, err = getFloat("LLM_TEMPERATURE", 0.4); err != nil {
		return Config{}, err
	}
	if cfg.LLM.Temperature < 0 || cfg.LLM.Temperature > 2 {
		return Config{}, fmt.Errorf("config: LLM_TEMPERATURE must be between 0 and 2")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be a valid duration: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config: %s must be > 0", key)
	}
	return d, nil
}

func getInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be an integer: %w", key, err)
	}
	return n, nil
}

func getFloat(key string, fallback float64) (float64, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be a number: %w", key, err)
	}
	return f, nil
}
