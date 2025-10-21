#!/bin/bash

# Script to fetch secrets from Google Secret Manager and create .env file
# Usage: ./fetch-secrets.sh [environment]

set -e

ENVIRONMENT=${1:-dev}
ENV_FILE=".env"

echo "Fetching secrets from Google Secret Manager for environment: $ENVIRONMENT"

# Get project ID from metadata (if on GCP) or from gcloud config
if curl -s -f -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/project/project-id > /dev/null 2>&1; then
    PROJECT_ID=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/project/project-id)
    echo "Running on GCP, detected project: $PROJECT_ID"
else
    PROJECT_ID=$(gcloud config get-value project 2>/dev/null)
    echo "Running locally, using gcloud project: $PROJECT_ID"
fi

# Function to fetch a secret
fetch_secret() {
    local secret_name="$1"
    local full_secret_name="${ENVIRONMENT}-${secret_name}"

    echo "Fetching secret: $full_secret_name"

    if gcloud secrets versions access latest --secret="$full_secret_name" --project="$PROJECT_ID" 2>/dev/null; then
        return 0
    else
        echo "Warning: Failed to fetch secret $full_secret_name" >&2
        return 1
    fi
}

# Create .env file
echo "Creating $ENV_FILE file..."

cat > "$ENV_FILE" << EOF
# Auto-generated environment file from Google Secret Manager
# Generated at: $(date)
# Environment: $ENVIRONMENT

# Database Configuration
DB_USER=postgres
DB_NAME=appdb
DB_PASSWORD=$(fetch_secret "db-password")

# JWT Configuration
JWT_SECRET=$(fetch_secret "jwt-secret")

# Email Configuration (SMTP)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=${SMTP_USER:-}
SMTP_PASSWORD=$(fetch_secret "smtp-password" || echo "")

# Google OAuth Configuration
GOOGLE_CLIENT_ID=${GOOGLE_CLIENT_ID:-}
GOOGLE_CLIENT_SECRET=$(fetch_secret "google-oauth-client-secret" || echo "")
EOF

# Add GCP-specific configuration if running on GCP
if [ -n "$PROJECT_ID" ]; then
    cat >> "$ENV_FILE" << EOF

# Google Cloud Configuration
GOOGLE_PROJECT_ID=$PROJECT_ID
GOOGLE_CREDENTIALS_PATH=/app/secrets/gcp-credentials.json
TRANSCODER_LOCATION=${TRANSCODER_LOCATION:-europe-north1}
STORAGE_BUCKET=${STORAGE_BUCKET:-${PROJECT_ID}-uploads}
EOF
fi

# Add external IP if available (for OAuth redirect URL)
if curl -s -f -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/instance/network-interfaces/0/access-configs/0/external-ip > /dev/null 2>&1; then
    EXTERNAL_IP=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/instance/network-interfaces/0/access-configs/0/external-ip)
    cat >> "$ENV_FILE" << EOF

# Application URLs
FRONTEND_URL=http://$EXTERNAL_IP
AUTH_SERVICE_URL=http://$EXTERNAL_IP:8080
UPLOAD_SERVICE_URL=http://$EXTERNAL_IP:8081
GOOGLE_REDIRECT_URL=http://$EXTERNAL_IP/api/v1/auth/oauth/google/callback
EOF
else
    cat >> "$ENV_FILE" << EOF

# Application URLs (local development)
FRONTEND_URL=http://localhost
AUTH_SERVICE_URL=http://localhost:8080
UPLOAD_SERVICE_URL=http://localhost:8081
GOOGLE_REDIRECT_URL=http://localhost/api/v1/auth/oauth/google/callback
EOF
fi

# Add upload configuration
cat >> "$ENV_FILE" << EOF

# Upload Configuration
MAX_FILE_SIZE=104857600
EOF

echo "✓ Environment file created successfully: $ENV_FILE"
echo ""
echo "Please review the file and add any missing values:"
echo "  - SMTP_USER"
echo "  - GOOGLE_CLIENT_ID"
echo "  - STORAGE_BUCKET (if different from default)"
echo ""
echo "To start services: docker-compose up -d"

