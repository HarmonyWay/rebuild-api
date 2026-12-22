// Package config reads and validates settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"

	placeholderSecret = "change-me-to-a-long-random-string"
	minSecretLen      = 32
)

type Config struct {
	Env         string
	HTTPAddr    string
	WebAppURL   string
	DatabaseURL string
	JWTSecret   string
	// TrustProxy takes the client IP from X-Forwarded-For. Enable it only
	// when the server is reachable solely through our reverse proxy.
	TrustProxy bool
}

func (c Config) IsDevelopment() bool { return c.Env == EnvDevelopment }

func Load() (Config, error) {
	c := Config{
		// Production is the default so a forgotten APP_ENV never weakens security.
		Env:         getenv("APP_ENV", EnvProduction),
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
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
	return c, errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
