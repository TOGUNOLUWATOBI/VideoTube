package secrets

import (
	"context"
	"fmt"
	"log"
	"os"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
	"google.golang.org/api/option"
)

// GetSecret retrieves a secret from Google Secret Manager only
// Requires GOOGLE_PROJECT_ID environment variable to be set
// For Docker: Also requires GOOGLE_APPLICATION_CREDENTIALS_JSON with service account key JSON
func GetSecret(secretName string, fallbackEnvVar string, defaultValue string) string {
	// Require GOOGLE_PROJECT_ID to be set
	projectID := os.Getenv("GOOGLE_PROJECT_ID")
	if projectID == "" {
		log.Fatalf("GOOGLE_PROJECT_ID environment variable must be set")
	}

	// Access Secret Manager
	ctx := context.Background()

	var client *secretmanager.Client
	var err error

	// Check if service account key JSON is provided as environment variable (for Docker)
	serviceAccountJSON := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS_JSON")
	if serviceAccountJSON != "" {
		log.Println("Using service account credentials from GOOGLE_APPLICATION_CREDENTIALS_JSON")
		client, err = secretmanager.NewClient(ctx, option.WithCredentialsJSON([]byte(serviceAccountJSON)))
	} else {
		// Use application default credentials (for local development with gcloud auth)
		log.Println("Using application default credentials")
		client, err = secretmanager.NewClient(ctx)
	}

	if err != nil {
		log.Fatalf("Failed to create Secret Manager client: %v", err)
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
		log.Printf("Failed to access secret %s: %v", secretName, err)
		if defaultValue != "" {
			log.Printf("Using default value for %s", secretName)
			return defaultValue
		}
		log.Fatalf("Required secret %s not found in Secret Manager and no default value provided", secretName)
	}

	secretValue := string(result.Payload.Data)
	log.Printf("Successfully retrieved secret: %s from Secret Manager", secretName)
	return secretValue
}

// MustGetSecret retrieves a secret and panics if not found (for required secrets)
func MustGetSecret(secretName string, fallbackEnvVar string) string {
	value := GetSecret(secretName, fallbackEnvVar, "")
	if value == "" {
		panic(fmt.Sprintf("Required secret %s (%s) not found in Secret Manager", secretName, fallbackEnvVar))
	}
	return value
}
