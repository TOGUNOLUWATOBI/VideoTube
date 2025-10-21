package config

import (
	"context"
	"fmt"
	"os"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
)

// SecretManager handles fetching secrets from Google Secret Manager
type SecretManager struct {
	client    *secretmanager.Client
	projectID string
	env       string
}

// NewSecretManager creates a new SecretManager instance
func NewSecretManager(ctx context.Context) (*SecretManager, error) {
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create secret manager client: %w", err)
	}

	projectID := os.Getenv("GOOGLE_PROJECT_ID")
	if projectID == "" {
		projectID = os.Getenv("GCP_PROJECT_ID")
	}
	if projectID == "" {
		return nil, fmt.Errorf("GOOGLE_PROJECT_ID environment variable is not set")
	}

	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "dev"
	}

	return &SecretManager{
		client:    client,
		projectID: projectID,
		env:       env,
	}, nil
}

// GetSecret fetches a secret from Google Secret Manager
func (sm *SecretManager) GetSecret(ctx context.Context, secretName string) (string, error) {
	// Build the resource name with environment prefix
	name := fmt.Sprintf("projects/%s/secrets/%s-%s/versions/latest",
		sm.projectID, sm.env, secretName)

	// Access the secret version
	req := &secretmanagerpb.AccessSecretVersionRequest{
		Name: name,
	}

	result, err := sm.client.AccessSecretVersion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to access secret %s: %w", secretName, err)
	}

	return string(result.Payload.Data), nil
}

// GetSecretOrEnv tries to fetch from Secret Manager, falls back to environment variable
func (sm *SecretManager) GetSecretOrEnv(ctx context.Context, secretName string, envVar string) string {
	// First try environment variable (for local development)
	if value := os.Getenv(envVar); value != "" {
		return value
	}

	// Then try Secret Manager
	value, err := sm.GetSecret(ctx, secretName)
	if err != nil {
		// Log error but don't fail
		fmt.Printf("Warning: Failed to fetch secret %s: %v\n", secretName, err)
		return ""
	}

	return value
}

// Close closes the Secret Manager client
func (sm *SecretManager) Close() error {
	return sm.client.Close()
}

// LoadConfigWithSecrets loads configuration with secrets from Secret Manager
func LoadConfigWithSecrets(ctx context.Context) (*Config, error) {
	// First try to load from environment variables (existing behavior)
	config, err := Load()
	if err == nil {
		// If all required env vars are set, return immediately
		return config, nil
	}

	// If environment variables are missing, try Secret Manager
	sm, err := NewSecretManager(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize secret manager: %w", err)
	}
	defer sm.Close()

	// Override secrets from Secret Manager if available
	if config.JWTSecret == "" {
		config.JWTSecret = sm.GetSecretOrEnv(ctx, "jwt-secret", "JWT_SECRET")
	}

	if config.SMTPPassword == "" {
		config.SMTPPassword = sm.GetSecretOrEnv(ctx, "smtp-password", "SMTP_PASSWORD")
	}

	if config.GoogleClientSecret == "" {
		config.GoogleClientSecret = sm.GetSecretOrEnv(ctx, "google-oauth-client-secret", "GOOGLE_CLIENT_SECRET")
	}

	// Validate required fields
	if config.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required but not found in env or Secret Manager")
	}

	return config, nil
}
