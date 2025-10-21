#!/bin/bash

# Deployment script for GCP VM
# This script should be run on the GCP compute instance after initial setup

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ENVIRONMENT=${1:-dev}

echo "=========================================="
echo "Deployment Script for Application"
echo "Environment: $ENVIRONMENT"
echo "=========================================="

# Check if running on GCP
if curl -s -f -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/project/project-id > /dev/null 2>&1; then
    echo "✓ Running on GCP"
    ON_GCP=true
else
    echo "⚠ Not running on GCP - some features may not work"
    ON_GCP=false
fi

# Check required tools
echo ""
echo "Checking required tools..."
command -v docker >/dev/null 2>&1 || { echo "✗ Docker is not installed"; exit 1; }
echo "✓ Docker: $(docker --version)"

command -v docker-compose >/dev/null 2>&1 || { echo "✗ Docker Compose is not installed"; exit 1; }
echo "✓ Docker Compose: $(docker-compose --version)"

if [ "$ON_GCP" = true ]; then
    command -v gcloud >/dev/null 2>&1 || { echo "✗ gcloud CLI is not installed"; exit 1; }
    echo "✓ gcloud CLI: $(gcloud --version | head -n1)"
fi

# Fetch secrets from Secret Manager
echo ""
echo "=========================================="
echo "Fetching secrets from Google Secret Manager"
echo "=========================================="

cd "$PROJECT_ROOT"

if [ "$ON_GCP" = true ]; then
    bash "$SCRIPT_DIR/fetch-secrets.sh" "$ENVIRONMENT"
else
    echo "Skipping secret fetch (not on GCP)"
    if [ ! -f .env ]; then
        echo "⚠ .env file not found. Copying from .env.example"
        cp .env.example .env
        echo "Please edit .env with your actual values"
        exit 1
    fi
fi

# Load environment variables
if [ -f .env ]; then
    echo "✓ Loading environment variables from .env"
    export $(cat .env | grep -v '^#' | xargs)
else
    echo "✗ .env file not found"
    exit 1
fi

# Check if GCP credentials exist
if [ "$ON_GCP" = true ]; then
    echo ""
    echo "Checking GCP credentials..."

    CREDS_DIR="$PROJECT_ROOT/secrets"
    mkdir -p "$CREDS_DIR"

    # Check if credentials file exists
    if [ ! -f "$CREDS_DIR/gcp-credentials.json" ]; then
        echo "⚠ GCP credentials not found at $CREDS_DIR/gcp-credentials.json"
        echo "Attempting to use application default credentials..."

        # For GCE instances, ADC should work automatically
        # But we'll create a placeholder file
        echo '{}' > "$CREDS_DIR/gcp-credentials.json"
    else
        echo "✓ GCP credentials found"
    fi
fi

# Pull latest code (if using git)
echo ""
echo "=========================================="
echo "Updating application code"
echo "=========================================="

if [ -d .git ]; then
    echo "Pulling latest changes from git..."
    git pull
else
    echo "Not a git repository - skipping pull"
fi

# Build and start services
echo ""
echo "=========================================="
echo "Building and starting Docker services"
echo "=========================================="

# Stop existing containers
echo "Stopping existing containers..."
docker-compose down || true

# Build images
echo "Building Docker images..."
docker-compose build --no-cache

# Start services
echo "Starting services..."
docker-compose up -d

# Wait for services to be healthy
echo ""
echo "Waiting for services to start..."
sleep 10

# Check service status
echo ""
echo "=========================================="
echo "Service Status"
echo "=========================================="
docker-compose ps

# Show logs
echo ""
echo "=========================================="
echo "Recent Logs"
echo "=========================================="
docker-compose logs --tail=50

# Display access information
echo ""
echo "=========================================="
echo "Deployment Complete!"
echo "=========================================="

if [ "$ON_GCP" = true ]; then
    EXTERNAL_IP=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/instance/network-interfaces/0/access-configs/0/external-ip)
    echo "Your application is accessible at:"
    echo "  Frontend:       http://$EXTERNAL_IP"
    echo "  Auth Service:   http://$EXTERNAL_IP:8080"
    echo "  Upload Service: http://$EXTERNAL_IP:8081"
else
    echo "Your application is accessible at:"
    echo "  Frontend:       http://localhost"
    echo "  Auth Service:   http://localhost:8080"
    echo "  Upload Service: http://localhost:8081"
fi

echo ""
echo "Useful commands:"
echo "  View logs:        docker-compose logs -f"
echo "  Restart services: docker-compose restart"
echo "  Stop services:    docker-compose down"
echo "  Check status:     docker-compose ps"
echo ""

