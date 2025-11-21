package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	OpenRouterAPIKey string
	OpenRouterAPIURL string
	GroqAPIKey       string
	GroqAPIURL       string
	MLModelURL       string
	Port             string

	// Database
	MongoURI string

	// JWT
	JWTSecretKey    string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	// Email
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	EmailFrom    string
	FrontendURL  string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := &Config{
		OpenRouterAPIKey: getEnv("OPENROUTER_API_KEY", ""),
		OpenRouterAPIURL: getEnv("OPENROUTER_API_URL", "https://openrouter.ai/api/v1/chat/completions"),
		GroqAPIKey:       getEnv("GROQ_API_KEY", ""),
		GroqAPIURL:       getEnv("GROQ_API_URL", "https://api.groq.com/openai/v1/chat/completions"),
		MLModelURL:       getEnv("ML_MODEL_URL", "http://localhost:5000/predict"),
		Port:             getEnv("PORT", "3000"),

		// Database
		MongoURI: getEnv("MONGO_URI", "mongodb://localhost:27017"),

		// JWT
		JWTSecretKey:    getEnv("JWT_SECRET_KEY", "your-super-secret-jwt-key-change-in-production"),
		AccessTokenTTL:  parseDuration(getEnv("ACCESS_TOKEN_TTL", "15m")),
		RefreshTokenTTL: parseDuration(getEnv("REFRESH_TOKEN_TTL", "168h")),

		// Email
		SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUsername: getEnv("SMTP_USERNAME", "diasalibek63@gmail.com"),
		SMTPPassword: getEnv("SMTP_PASSWORD", "xhmsnixnzowbrrnt"),
		EmailFrom:    getEnv("EMAIL_FROM", "diasalibek63@gmail.com"),
		FrontendURL:  getEnv("FRONTEND_URL", "http://localhost:3000"),
	}

	if cfg.OpenRouterAPIKey == "" && cfg.GroqAPIKey == "" {
		log.Fatal("Either OPENROUTER_API_KEY or GROQ_API_KEY is required")
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseDuration(s string) time.Duration {
	// Поддержка формата с днями (например, "7d")
	if len(s) > 1 && s[len(s)-1] == 'd' {
		days := s[:len(s)-1]
		if daysInt, err := time.ParseDuration(days + "h"); err == nil {
			return daysInt * 24 // Конвертируем дни в часы
		}
	}

	d, err := time.ParseDuration(s)
	if err != nil {
		log.Printf("Invalid duration %s, using default", s)
		return 15 * time.Minute
	}
	return d
}
