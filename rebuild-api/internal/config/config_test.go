package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadFromEnvRequiresAPIKey(t *testing.T) {
	t.Setenv("LLM_API_KEY", "")
	t.Setenv("LLM_MODEL", "kimi-test")

	_, err := loadFromEnv()
	if err == nil || !strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Fatalf("expected LLM_API_KEY error, got: %v", err)
	}
}

func TestLoadFromEnvRequiresModel(t *testing.T) {
	t.Setenv("LLM_API_KEY", "key")
	t.Setenv("LLM_MODEL", "")

	_, err := loadFromEnv()
	if err == nil || !strings.Contains(err.Error(), "LLM_MODEL") {
		t.Fatalf("expected LLM_MODEL error, got: %v", err)
	}
}

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Setenv("LLM_API_KEY", "key")
	t.Setenv("LLM_MODEL", "kimi-test")
	t.Setenv("LLM_BASE_URL", "")
	t.Setenv("LLM_TIMEOUT", "")
	t.Setenv("LLM_MAX_RETRIES", "")
	t.Setenv("LLM_MAX_OUTPUT_TOKENS", "")
	t.Setenv("LLM_TEMPERATURE", "")

	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LLM.BaseURL != defaultLLMBaseURL {
		t.Errorf("unexpected base URL: %q", cfg.LLM.BaseURL)
	}
	if cfg.LLM.Timeout != 60*time.Second {
		t.Errorf("unexpected timeout: %s", cfg.LLM.Timeout)
	}
	if cfg.LLM.MaxRetries != 1 {
		t.Errorf("unexpected max retries: %d", cfg.LLM.MaxRetries)
	}
	if cfg.LLM.MaxOutputTokens != 4000 {
		t.Errorf("unexpected max output tokens: %d", cfg.LLM.MaxOutputTokens)
	}
	if cfg.LLM.Temperature != 0.4 {
		t.Errorf("unexpected temperature: %f", cfg.LLM.Temperature)
	}
}

func TestLoadFromEnvOverrides(t *testing.T) {
	t.Setenv("LLM_API_KEY", "key")
	t.Setenv("LLM_MODEL", "kimi-test")
	t.Setenv("LLM_BASE_URL", "https://example.com/v1")
	t.Setenv("LLM_TIMEOUT", "30s")
	t.Setenv("LLM_MAX_RETRIES", "3")
	t.Setenv("LLM_MAX_OUTPUT_TOKENS", "2000")
	t.Setenv("LLM_TEMPERATURE", "0.7")

	cfg, err := loadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LLM.BaseURL != "https://example.com/v1" ||
		cfg.LLM.Timeout != 30*time.Second ||
		cfg.LLM.MaxRetries != 3 ||
		cfg.LLM.MaxOutputTokens != 2000 ||
		cfg.LLM.Temperature != 0.7 {
		t.Errorf("overrides not applied: %+v", cfg.LLM)
	}
}

func TestLoadFromEnvInvalidValues(t *testing.T) {
	t.Setenv("LLM_API_KEY", "key")
	t.Setenv("LLM_MODEL", "kimi-test")

	for _, tc := range []struct {
		key   string
		value string
	}{
		{"LLM_TIMEOUT", "abc"},
		{"LLM_TIMEOUT", "-5s"},
		{"LLM_MAX_RETRIES", "x"},
		{"LLM_MAX_RETRIES", "-1"},
		{"LLM_MAX_OUTPUT_TOKENS", "0"},
		{"LLM_TEMPERATURE", "hot"},
		{"LLM_TEMPERATURE", "3"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			if _, err := loadFromEnv(); err == nil {
				t.Errorf("expected error for %s=%s", tc.key, tc.value)
			}
		})
	}
}
