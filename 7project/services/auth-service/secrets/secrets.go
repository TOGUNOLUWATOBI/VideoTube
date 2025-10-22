package secrets

import (
	"context"
	"fmt"
	"log"
	"os"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
)

// GetSecret retrieves a secret from Google Secret Manager or falls back to environment variable
// Priority: 1. GCP Secret Manager, 2. Environment Variable, 3. Default Value
func GetSecret(secretName string, fallbackEnvVar string, defaultValue string) string {
	// First, check if it's already set as an environment variable (for local development)
	if envValue := os.Getenv(fallbackEnvVar); envValue != "" {
		log.Printf("Using environment variable for %s", fallbackEnvVar)
		return envValue
	}

	// Try to get from Secret Manager
	projectID := os.Getenv("GOOGLE_PROJECT_ID")
	if projectID == "" {
		// If no project ID, we're running locally, use default
		log.Printf("No GOOGLE_PROJECT_ID found, using default value for %s", secretName)
		if defaultValue != "" {
			return defaultValue
		}
		return ""
	}

	// Access Secret Manager
	ctx := context.Background()
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		log.Printf("Failed to create Secret Manager client: %v, using default", err)
		return defaultValue
	}
	defer client.Close()

	// Build the resource name
	secretPath := fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectID, secretName)

	// Access the secret
	req := &secretmanagerpb.AccessSecretVersionRequest{
		Name: secretPath,
	}

	result, err := client.AccessSecretVersion(ctx, req)
	if err != nil {
		log.Printf("Failed to access secret %s: %v, using default", secretName, err)
		return defaultValue
	}

	secretValue := string(result.Payload.Data)
	log.Printf("Successfully retrieved secret: %s from Secret Manager", secretName)
	return secretValue
}

// MustGetSecret retrieves a secret and panics if not found (for required secrets)
func MustGetSecret(secretName string, fallbackEnvVar string) string {
	value := GetSecret(secretName, fallbackEnvVar, "")
	if value == "" {
		panic(fmt.Sprintf("Required secret %s (%s) not found in Secret Manager or environment", secretName, fallbackEnvVar))
	}
	return value
}
