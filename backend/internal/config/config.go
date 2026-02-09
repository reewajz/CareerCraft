package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server
	Environment    string
	Port           string
	AllowedOrigins []string

	// Database
	DatabaseURL string

	// Redis
	RedisURL string

	// JWT
	JWTSecret        string
	JWTExpiry        string
	RefreshJWTExpiry string

	// OAuth - Google
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	// OAuth - GitHub
	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string

	// AI - Default (Free: Groq)
	DefaultAIProvider string
	GroqAPIKey        string
	GroqModel         string

	// AI - OpenAI (optional, user-provided)
	OpenAIModel string

	// Frontend URL (for OAuth redirects)
	FrontendURL string
}

func Load() (*Config, error) {
	// Load .env file if exists (development)
	_ = godotenv.Load()

	cfg := &Config{
		Environment:    getEnv("ENVIRONMENT", "development"),
		Port:           getEnv("PORT", "8080"),
		AllowedOrigins: []string{getEnv("FRONTEND_URL", "http://localhost:3000")},

		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/resume_matcher?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),

		JWTSecret:        getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		JWTExpiry:        getEnv("JWT_EXPIRY", "24h"),
		RefreshJWTExpiry: getEnv("REFRESH_JWT_EXPIRY", "168h"),

		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/google/callback"),

		GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		GitHubRedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/api/v1/auth/github/callback"),

		DefaultAIProvider: getEnv("DEFAULT_AI_PROVIDER", "groq"),
		GroqAPIKey:        os.Getenv("GROQ_API_KEY"),
		GroqModel:         getEnv("GROQ_MODEL", "llama-3.1-70b-versatile"),

		OpenAIModel: getEnv("OPENAI_MODEL", "gpt-4-turbo-preview"),

		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
	}

	// Validate required configs
	if cfg.JWTSecret == "your-super-secret-jwt-key-change-in-production" && cfg.Environment == "production" {
		return nil, fmt.Errorf("JWT_SECRET must be set in production")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
