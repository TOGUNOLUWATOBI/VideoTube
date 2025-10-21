#!/bin/bash

# Setup CORS for Google Cloud Storage bucket
# This allows the frontend to stream videos from the bucket

BUCKET_NAME="dat510-group20-testbucket"
CORS_CONFIG="cors-config.json"

echo "Setting up CORS configuration for bucket: ${BUCKET_NAME}"
echo "Using configuration file: ${CORS_CONFIG}"

# Check if gcloud is installed
if ! command -v gcloud &> /dev/null; then
    echo "Error: gcloud CLI is not installed. Please install it first."
    echo "Visit: https://cloud.google.com/sdk/docs/install"
    exit 1
fi

# Apply CORS configuration
gcloud storage buckets update gs://${BUCKET_NAME} --cors-file=${CORS_CONFIG}

if [ $? -eq 0 ]; then
    echo "✅ CORS configuration applied successfully!"
    echo ""
    echo "The bucket now allows:"
    echo "  - Origins: http://localhost:5173, http://localhost:3000, http://localhost:8080"
    echo "  - Methods: GET, HEAD, OPTIONS"
    echo "  - Response Headers: Content-Type, Content-Length, Content-Range, Range"
    echo ""
    echo "You can now stream videos from the bucket on your frontend."
else
    echo "❌ Failed to apply CORS configuration"
    exit 1
fi

