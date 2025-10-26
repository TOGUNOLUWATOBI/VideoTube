#!/bin/bash

# Bootstrap script to fetch GCP credentials and start Docker Compose
# This script uses your gcloud user authentication to fetch the service account key

set -e

echo "🔐 Auth Service - GCP Secret Manager Bootstrap"
echo "=============================================="
echo ""

# Check if gcloud is installed
if ! command -v gcloud &> /dev/null; then
    echo "❌ Error: gcloud CLI is not installed"
    echo "Please install it from: https://cloud.google.com/sdk/docs/install"
    exit 1
fi

# Check if user is authenticated
if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" &> /dev/null; then
    echo "❌ Error: You are not authenticated with gcloud"
    echo "Please run: gcloud auth login"
    exit 1
fi

# Set project ID
export GOOGLE_PROJECT_ID="dat-515-475115"
echo "✓ Using GCP Project: $GOOGLE_PROJECT_ID"

# Check if user has access to the project
if ! gcloud projects describe $GOOGLE_PROJECT_ID &> /dev/null; then
    echo "❌ Error: Cannot access project $GOOGLE_PROJECT_ID"
    echo "Please ensure you have the correct permissions"
    exit 1
fi

echo ""
echo "📥 Fetching service account credentials from Secret Manager..."

# Fetch the service account key from Secret Manager
SERVICE_ACCOUNT_KEY=$(gcloud secrets versions access latest \
    --secret="auth-service-account-key" \
    --project="$GOOGLE_PROJECT_ID" 2>&1)

if [ $? -ne 0 ]; then
    echo "❌ Error: Failed to fetch service account credentials"
    echo "$SERVICE_ACCOUNT_KEY"
    echo ""
    echo "Make sure the secret 'auth-service-account-key' exists in Secret Manager"
    echo "To create it, follow the instructions in GCP_SECRETS_SETUP.md"
    exit 1
fi

export GOOGLE_APPLICATION_CREDENTIALS_JSON="$SERVICE_ACCOUNT_KEY"
echo "✓ Successfully retrieved service account credentials"

# Create .env file for docker-compose
echo ""
echo "📝 Creating .env file for Docker Compose..."
cat > .env << 'EOF'
GOOGLE_PROJECT_ID=dat-515-475115
EOF

# Append the JSON credential properly escaped
echo "GOOGLE_APPLICATION_CREDENTIALS_JSON='$SERVICE_ACCOUNT_KEY'" >> .env

echo "✓ .env file created"

echo ""
echo "🚀 Starting Docker Compose..."
echo ""

# Start docker-compose
docker-compose up --build "$@"

# Clean up .env file on exit (optional, for security)
cleanup() {
    echo ""
    echo "🧹 Cleaning up .env file..."
    rm -f .env
    echo "✓ Done"
}
trap cleanup EXIT
