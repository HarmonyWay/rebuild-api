// Package config reads and validates settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"

	placeholderSecret = "change-me-to-a-long-random-string"
	minSecretLen      = 32

	defaultLLMBaseURL = "https://api.moonshot.ai/v1"
)

type Config struct {
	Env         string
	HTTPAddr    string
	WebAppURL   string
	DatabaseURL string
	JWTSecret   string
	// LogLevel is debug, info, warn or error; debug by default in development.
	LogLevel string
	// TrustProxy takes the client IP from X-Forwarded-For. Enable it only
	// when the server is reachable solely through our reverse proxy.
	TrustProxy bool
	LLM        LLMConfig
	Plans      PlansConfig
	// AdminUserIDs may open the admin endpoints (the metrics report). IDs,
	// not emails: signup does not verify email ownership, so anyone could
	// register an admin's address first; an ID exists only once the real
	// person has an account. Find it in GET /api/v1/me.
	AdminUserIDs []uuid.UUID
	// MetricsExclude are addresses ("me@x.com") and domains ("@example.com")
	// left out of the metrics report: the team's own and test accounts.
	MetricsExclude []string
}

// PlansConfig controls plan generation.
type PlansConfig struct {
	// Workers is how many plans are generated at once.
	Workers int
	// DailyLimit is how many plans one user may generate in 24 hours.
	DailyLimit int
}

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

func (c Config) IsDevelopment() bool { return c.Env == EnvDevelopment }

// Load reads configuration from the environment, loading a local .env file
// first if there is one. Variables already set in the environment win.
func Load() (Config, error) {
	_ = godotenv.Load()
	return loadFromEnv()
}

// loadFromEnv reports every invalid setting at once, not only the first.
func loadFromEnv() (Config, error) {
	c := Config{
		// Production is the default so a forgotten APP_ENV never weakens security.
		Env:         getEnv("APP_ENV", EnvProduction),
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
		WebAppURL:   os.Getenv("WEB_APP_URL"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}

	var errs []error
	if c.Env != EnvDevelopment && c.Env != EnvProduction {
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q, got %q", EnvDevelopment, EnvProduction, c.Env))
	}
	if c.WebAppURL == "" {
		errs = append(errs, errors.New("WEB_APP_URL is required"))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if len(c.JWTSecret) < minSecretLen {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d characters", minSecretLen))
	}
	if !c.IsDevelopment() && c.JWTSecret == placeholderSecret {
		errs = append(errs, errors.New("JWT_SECRET still has the example value"))
	}
	if v := os.Getenv("TRUST_PROXY"); v != "" {
		trust, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, errors.New("TRUST_PROXY must be true or false"))
		}
		c.TrustProxy = trust
	}

	defaultLevel := "info"
	if c.IsDevelopment() {
		defaultLevel = "debug"
	}
	c.LogLevel = getEnv("LOG_LEVEL", defaultLevel)
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL must be debug, info, warn or error, got %q", c.LogLevel))
	}

	var llmErrs []error
	c.LLM, llmErrs = loadLLM()
	errs = append(errs, llmErrs...)

	var err error
	if c.Plans.Workers, err = getInt("PLAN_WORKERS", 3); err != nil {
		errs = append(errs, err)
	} else if c.Plans.Workers < 1 || c.Plans.Workers > 20 {
		errs = append(errs, errors.New("PLAN_WORKERS must be between 1 and 20"))
	}
	if c.Plans.DailyLimit, err = getInt("PLAN_DAILY_LIMIT", 3); err != nil {
		errs = append(errs, err)
	} else if c.Plans.DailyLimit < 1 {
		errs = append(errs, errors.New("PLAN_DAILY_LIMIT must be at least 1"))
	}

	for _, s := range emailList("ADMIN_USER_IDS") {
		id, err := uuid.Parse(s)
		if err != nil {
			errs = append(errs, fmt.Errorf("ADMIN_USER_IDS: %q is not a user id", s))
			continue
		}
		c.AdminUserIDs = append(c.AdminUserIDs, id)
	}
	c.MetricsExclude = emailList("METRICS_EXCLUDE")
	for _, e := range c.MetricsExclude {
		if !strings.Contains(e, "@") || strings.Count(e, "@") > 1 {
			errs = append(errs, fmt.Errorf("METRICS_EXCLUDE: %q is neither an address nor an @domain", e))
		}
	}

	return c, errors.Join(errs...)
}

// emailList reads a comma-separated list, trimmed and in lower case like
// stored emails and UUIDs.
func emailList(key string) []string {
	var out []string
	for s := range strings.SplitSeq(os.Getenv(key), ",") {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func loadLLM() (LLMConfig, []error) {
	llm := LLMConfig{
		BaseURL: getEnv("LLM_BASE_URL", defaultLLMBaseURL),
		APIKey:  os.Getenv("LLM_API_KEY"),
		Model:   os.Getenv("LLM_MODEL"),
	}
	var errs []error
	add := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	if llm.APIKey == "" {
		add(errors.New("LLM_API_KEY is required"))
	}
	if llm.Model == "" {
		add(errors.New("LLM_MODEL is required (use the current Kimi model ID from the Moonshot console)"))
	}

	var err error
	llm.Timeout, err = getDuration("LLM_TIMEOUT", 60*time.Second)
	add(err)

	llm.MaxRetries, err = getInt("LLM_MAX_RETRIES", 1)
	add(err)
	if err == nil && llm.MaxRetries < 0 {
		add(errors.New("LLM_MAX_RETRIES must be >= 0"))
	}

	// Russian text is token-expensive (~1 token per 2-3 Cyrillic chars), and the
	// validator allows up to 6000 chars per details section: 4000 tokens truncates
	// long plans, so the default budget is 8000.
	llm.MaxOutputTokens, err = getInt("LLM_MAX_OUTPUT_TOKENS", 8000)
	add(err)
	if err == nil && llm.MaxOutputTokens <= 0 {
		add(errors.New("LLM_MAX_OUTPUT_TOKENS must be > 0"))
	}

	llm.Temperature, err = getFloat("LLM_TEMPERATURE", 0.4)
	add(err)
	if err == nil && (llm.Temperature < 0 || llm.Temperature > 2) {
		add(errors.New("LLM_TEMPERATURE must be between 0 and 2"))
	}
	return llm, errs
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
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s must be > 0", key)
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
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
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
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}
	return f, nil
}
