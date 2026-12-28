package config

import (
	"strings"
	"testing"
	"time"
)

// setValidEnv sets a complete valid configuration; tests then change one thing.
func setValidEnv(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"APP_ENV":          EnvDevelopment,
		"HTTP_ADDR":        "",
		"WEB_APP_URL":      "http://localhost:5173",
		"DATABASE_URL":     "postgres://localhost/test",
		"JWT_SECRET":       "0123456789abcdef0123456789abcdef",
		"TRUST_PROXY":      "",
		"LOG_LEVEL":        "",
		"LLM_API_KEY":      "key",
		"LLM_MODEL":        "kimi-test",
		"PLAN_WORKERS":     "",
		"PLAN_DAILY_LIMIT": "",
		"ADMIN_USER_IDS":   "",
		"METRICS_EXCLUDE":  "",
	} {
		t.Setenv(k, v)
	}
}

func TestLoadJWTSecret(t *testing.T) {
	tests := []struct {
		name, env, secret string
		wantErr           bool
	}{
		{"example secret in development", "development", placeholderSecret, false},
		{"example secret in production", "production", placeholderSecret, true},
		{"example secret without APP_ENV", "", placeholderSecret, true},
		{"short secret", "development", "short", true},
		{"strong secret in production", "production", "0123456789abcdef0123456789abcdef", false},
		{"unknown environment", "staging", "0123456789abcdef0123456789abcdef", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv("APP_ENV", tt.env)
			t.Setenv("JWT_SECRET", tt.secret)
			if _, err := loadFromEnv(); (err != nil) != tt.wantErr {
				t.Fatalf("loadFromEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadLogLevel(t *testing.T) {
	tests := []struct {
		env, level, want string
		wantErr          bool
	}{
		{EnvDevelopment, "", "debug", false},
		{EnvProduction, "", "info", false},
		{EnvProduction, "warn", "warn", false},
		{EnvDevelopment, "verbose", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.env+"/"+tt.level, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv("APP_ENV", tt.env)
			t.Setenv("LOG_LEVEL", tt.level)
			cfg, err := loadFromEnv()
			if (err != nil) != tt.wantErr {
				t.Fatalf("loadFromEnv() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && cfg.LogLevel != tt.want {
				t.Fatalf("LogLevel = %q, want %q", cfg.LogLevel, tt.want)
			}
		})
	}
}

func TestLoadReportsAllErrors(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("LLM_API_KEY", "")
	_, err := loadFromEnv()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") || !strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Fatalf("error = %v, want both DATABASE_URL and LLM_API_KEY", err)
	}
}

func TestLoadFromEnvRequiresAPIKey(t *testing.T) {
	setValidEnv(t)
	t.Setenv("LLM_API_KEY", "")
	t.Setenv("LLM_MODEL", "kimi-test")

	_, err := loadFromEnv()
	if err == nil || !strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Fatalf("expected LLM_API_KEY error, got: %v", err)
	}
}

func TestLoadFromEnvRequiresModel(t *testing.T) {
	setValidEnv(t)
	t.Setenv("LLM_API_KEY", "key")
	t.Setenv("LLM_MODEL", "")

	_, err := loadFromEnv()
	if err == nil || !strings.Contains(err.Error(), "LLM_MODEL") {
		t.Fatalf("expected LLM_MODEL error, got: %v", err)
	}
}

func TestLoadFromEnvDefaults(t *testing.T) {
	setValidEnv(t)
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
	if cfg.LLM.MaxOutputTokens != 8000 {
		t.Errorf("unexpected max output tokens: %d", cfg.LLM.MaxOutputTokens)
	}
	if cfg.LLM.Temperature != 0.4 {
		t.Errorf("unexpected temperature: %f", cfg.LLM.Temperature)
	}
}

func TestLoadFromEnvOverrides(t *testing.T) {
	setValidEnv(t)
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
	setValidEnv(t)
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

func TestLoadPlans(t *testing.T) {
	setValidEnv(t)
	cfg, err := loadFromEnv()
	if err != nil || cfg.Plans.Workers != 3 || cfg.Plans.DailyLimit != 3 {
		t.Fatalf("defaults: %+v, %v", cfg.Plans, err)
	}
	for _, tc := range []struct{ key, value string }{
		{"PLAN_WORKERS", "0"}, {"PLAN_WORKERS", "21"}, {"PLAN_WORKERS", "many"},
		{"PLAN_DAILY_LIMIT", "0"}, {"PLAN_DAILY_LIMIT", "x"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tc.key, tc.value)
			if _, err := loadFromEnv(); err == nil {
				t.Errorf("expected error for %s=%s", tc.key, tc.value)
			}
		})
	}
}

func TestLoadEmailLists(t *testing.T) {
	setValidEnv(t)
	t.Setenv("ADMIN_USER_IDS", " 0E7F3B5A-1C2D-4E5F-8A9B-0C1D2E3F4A5B, ,")
	t.Setenv("METRICS_EXCLUDE", "me@gmail.com,@Example.COM")
	c, err := loadFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.AdminUserIDs) != 1 || c.AdminUserIDs[0].String() != "0e7f3b5a-1c2d-4e5f-8a9b-0c1d2e3f4a5b" {
		t.Errorf("AdminUserIDs = %v", c.AdminUserIDs)
	}
	if strings.Join(c.MetricsExclude, "|") != "me@gmail.com|@example.com" {
		t.Errorf("MetricsExclude = %q", c.MetricsExclude)
	}

	for key, value := range map[string]string{
		"ADMIN_USER_IDS":  "karim@example.com", // emails are not accepted
		"METRICS_EXCLUDE": "example.com",       // neither an address nor @domain
	} {
		setValidEnv(t)
		t.Setenv(key, value)
		if _, err := loadFromEnv(); err == nil || !strings.Contains(err.Error(), key) {
			t.Errorf("%s=%q: err = %v", key, value, err)
		}
	}
}
