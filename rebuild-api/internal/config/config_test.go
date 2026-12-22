package config

import "testing"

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
			t.Setenv("APP_ENV", tt.env)
			t.Setenv("JWT_SECRET", tt.secret)
			t.Setenv("DATABASE_URL", "postgres://localhost/test")
			t.Setenv("WEB_APP_URL", "http://localhost:5173")
			t.Setenv("TRUST_PROXY", "")
			if _, err := Load(); (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
