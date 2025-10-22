#!/bin/bash

# Script to retrieve service account key from GCP Secret Manager
# This allows deployment without committing the key to git

set -e

PROJECT_ID="dat-515-475115"
SECRET_NAME="upload-service-account-key"
OUTPUT_FILE="secrets/dat-515-475115-9a1ae9f51a6e.json"

echo "🔐 Retrieving service account key from Secret Manager..."

# Create secrets directory if it doesn't exist
mkdir -p secrets

# Retrieve the secret and save it to file
gcloud secrets versions access latest \
    --secret="$SECRET_NAME" \
    --project="$PROJECT_ID" \
    > "$OUTPUT_FILE"

echo "✅ Service account key retrieved successfully!"
echo "📁 Saved to: $OUTPUT_FILE"

