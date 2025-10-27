package config

import (
	"auth/secrets"
	"errors"
	"os"
)

// Config holds the application's configuration.
type Config struct {
	Port                  string
	DatabaseURL           string
	JWTSecret             string
	GoogleClientID        string
	GoogleClientSecret    string
	GoogleRedirectURL     string
	MicrosoftClientID     string
	MicrosoftClientSecret string
	MicrosoftRedirectURL  string
	// Email configuration
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	// SendGrid configuration
	SendGridAPIKey string
	SendGridFrom   string
	// Frontend URL for email links
	FrontendURL string
}

// Load reads configuration from Secret Manager (GCP) or environment variables (local).
// Priority: 1. GCP Secret Manager, 2. Environment Variable, 3. Default Value
func Load() (*Config, error) {
	port := getEnvWithDefault("PORT", "8081")

	// Required secrets - will fail if not found
	databaseURL := secrets.GetSecret("auth-database-url", "DATABASE_URL", "")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL not found in Secret Manager or environment")
	}

	jwtSecret := secrets.GetSecret("jwt-secret", "JWT_SECRET", "")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET not found in Secret Manager or environment")
	}

	// OAuth secrets - optional for local development
	googleClientID := secrets.GetSecret("google-client-id", "GOOGLE_CLIENT_ID", "")
	googleClientSecret := secrets.GetSecret("google-client-secret", "GOOGLE_CLIENT_SECRET", "")
	googleRedirectURL := secrets.GetSecret("google-redirect-url", "GOOGLE_REDIRECT_URL", "http://localhost:5173/oauth-callback")

	microsoftClientID := secrets.GetSecret("microsoft-client-id", "MICROSOFT_CLIENT_ID", "")
	microsoftClientSecret := secrets.GetSecret("microsoft-client-secret", "MICROSOFT_CLIENT_SECRET", "")
	microsoftRedirectURL := secrets.GetSecret("microsoft-redirect-url", "MICROSOFT_REDIRECT_URL", "http://localhost:5173/oauth-callback")

	// Email secrets - optional
	sendGridAPIKey := secrets.GetSecret("sendgrid-api-key", "SENDGRID_API_KEY", "")

	return &Config{
		Port:                  port,
		DatabaseURL:           databaseURL,
		JWTSecret:             jwtSecret,
		GoogleClientID:        googleClientID,
		GoogleClientSecret:    googleClientSecret,
		GoogleRedirectURL:     googleRedirectURL,
		MicrosoftClientID:     microsoftClientID,
		MicrosoftClientSecret: microsoftClientSecret,
		MicrosoftRedirectURL:  microsoftRedirectURL,
		SMTPHost:              os.Getenv("SMTP_HOST"),
		SMTPPort:              os.Getenv("SMTP_PORT"),
		SMTPUsername:          os.Getenv("SMTP_USERNAME"),
		SMTPPassword:          os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:              os.Getenv("SMTP_FROM"),
		SendGridAPIKey:        sendGridAPIKey,
		SendGridFrom:          getEnvWithDefault("SENDGRID_FROM", "oltog2574@uis.no"),
		FrontendURL:           getEnvWithDefault("FRONTEND_URL", "http://localhost:3000"),
	}, nil
}

func getEnvWithDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
