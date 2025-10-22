#!/bin/bash

# VideoTube Application - GCP Deployment Script
# This script automates the deployment of the VideoTube application to Google Cloud Platform

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
PROJECT_ID="dat-515-475115"
REGION="us-central1"
ZONE="us-central1-a"

echo -e "${GREEN}╔════════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║   VideoTube GCP Deployment Script         ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════════╝${NC}"
echo ""

# Function to print section headers
print_section() {
    echo ""
    echo -e "${YELLOW}▶ $1${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
}

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
print_section "Checking Prerequisites"

if ! command_exists gcloud; then
    echo -e "${RED}✗ gcloud CLI not found. Please install it first.${NC}"
    echo "Visit: https://cloud.google.com/sdk/docs/install"
    exit 1
fi
echo -e "${GREEN}✓ gcloud CLI found${NC}"

if ! command_exists docker; then
    echo -e "${RED}✗ Docker not found. Please install it first.${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker found${NC}"

# Set project
print_section "Setting up GCP Project"
gcloud config set project $PROJECT_ID
gcloud config set run/region $REGION
echo -e "${GREEN}✓ Project set to: $PROJECT_ID${NC}"
echo -e "${GREEN}✓ Region set to: $REGION${NC}"

# Enable APIs
print_section "Enabling Required GCP APIs"
echo "This may take a few minutes..."

gcloud services enable \
    run.googleapis.com \
    sqladmin.googleapis.com \
    secretmanager.googleapis.com \
    cloudbuild.googleapis.com \
    storage.googleapis.com \
    transcoder.googleapis.com \
    vpcaccess.googleapis.com \
    compute.googleapis.com \
    --quiet

echo -e "${GREEN}✓ All required APIs enabled${NC}"

# Create Cloud SQL instances
print_section "Setting Up Cloud SQL Databases"

echo "Creating auth-db instance..."
if gcloud sql instances describe auth-db --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ auth-db already exists, skipping...${NC}"
else
    echo "Enter a secure password for auth-db root user:"
    read -s AUTH_DB_PASSWORD

    gcloud sql instances create auth-db \
        --database-version=POSTGRES_15 \
        --tier=db-f1-micro \
        --region=$REGION \
        --root-password=$AUTH_DB_PASSWORD \
        --database-flags=max_connections=100 \
        --quiet

    gcloud sql databases create auth_db --instance=auth-db --quiet
    gcloud sql users create auth_user --instance=auth-db --password=$AUTH_DB_PASSWORD --quiet
    echo -e "${GREEN}✓ auth-db created${NC}"
fi

echo "Creating upload-db instance..."
if gcloud sql instances describe upload-db --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ upload-db already exists, skipping...${NC}"
else
    echo "Enter a secure password for upload-db root user:"
    read -s UPLOAD_DB_PASSWORD

    gcloud sql instances create upload-db \
        --database-version=POSTGRES_15 \
        --tier=db-f1-micro \
        --region=$REGION \
        --root-password=$UPLOAD_DB_PASSWORD \
        --database-flags=max_connections=100 \
        --quiet

    gcloud sql databases create upload_db --instance=upload-db --quiet
    gcloud sql users create upload_user --instance=upload-db --password=$UPLOAD_DB_PASSWORD --quiet
    echo -e "${GREEN}✓ upload-db created${NC}"
fi

# Create secrets
print_section "Setting Up Secrets in Secret Manager"

create_secret() {
    local secret_name=$1
    local secret_value=$2

    if gcloud secrets describe $secret_name --quiet 2>/dev/null; then
        echo -e "${YELLOW}⚠ Secret $secret_name already exists, updating...${NC}"
        echo -n "$secret_value" | gcloud secrets versions add $secret_name --data-file=-
    else
        echo -n "$secret_value" | gcloud secrets create $secret_name --data-file=-
        echo -e "${GREEN}✓ Created secret: $secret_name${NC}"
    fi
}

echo "Enter JWT secret (min 32 characters):"
read -s JWT_SECRET
create_secret "jwt-secret" "$JWT_SECRET"

echo "Enter Google OAuth Client ID:"
read GOOGLE_CLIENT_ID
create_secret "google-client-id" "$GOOGLE_CLIENT_ID"

echo "Enter Google OAuth Client Secret:"
read -s GOOGLE_CLIENT_SECRET
create_secret "google-client-secret" "$GOOGLE_CLIENT_SECRET"

echo "Enter Microsoft OAuth Client ID:"
read MICROSOFT_CLIENT_ID
create_secret "microsoft-client-id" "$MICROSOFT_CLIENT_ID"

echo "Enter Microsoft OAuth Client Secret:"
read -s MICROSOFT_CLIENT_SECRET
create_secret "microsoft-client-secret" "$MICROSOFT_CLIENT_SECRET"

echo "Enter SendGrid API Key (or press Enter to skip):"
read -s SENDGRID_API_KEY
if [ -n "$SENDGRID_API_KEY" ]; then
    create_secret "sendgrid-api-key" "$SENDGRID_API_KEY"
fi

# Build and deploy services
print_section "Building and Deploying Auth Service"

cd services/auth-service
echo "Building Docker image..."
gcloud builds submit --tag gcr.io/$PROJECT_ID/auth-service:latest --quiet

echo "Deploying to Cloud Run..."
gcloud run deploy auth-service \
    --image gcr.io/$PROJECT_ID/auth-service:latest \
    --platform managed \
    --region $REGION \
    --allow-unauthenticated \
    --add-cloudsql-instances $PROJECT_ID:$REGION:auth-db \
    --set-env-vars PORT=8080 \
    --set-secrets DATABASE_URL=auth-database-url:latest \
    --set-secrets JWT_SECRET=jwt-secret:latest \
    --set-secrets GOOGLE_CLIENT_ID=google-client-id:latest \
    --set-secrets GOOGLE_CLIENT_SECRET=google-client-secret:latest \
    --set-secrets MICROSOFT_CLIENT_ID=microsoft-client-id:latest \
    --set-secrets MICROSOFT_CLIENT_SECRET=microsoft-client-secret:latest \
    --memory 512Mi \
    --cpu 1 \
    --max-instances 10 \
    --timeout 300 \
    --quiet

AUTH_SERVICE_URL=$(gcloud run services describe auth-service --region=$REGION --format='value(status.url)')
echo -e "${GREEN}✓ Auth Service deployed at: $AUTH_SERVICE_URL${NC}"

cd ../..

print_section "Building and Deploying Upload Service"

cd services/upload-service
echo "Building Docker image..."
gcloud builds submit --tag gcr.io/$PROJECT_ID/upload-service:latest --quiet

echo "Deploying to Cloud Run..."
gcloud run deploy upload-service \
    --image gcr.io/$PROJECT_ID/upload-service:latest \
    --platform managed \
    --region $REGION \
    --allow-unauthenticated \
    --add-cloudsql-instances $PROJECT_ID:$REGION:upload-db \
    --set-env-vars PORT=8080 \
    --set-env-vars AUTH_SERVICE_URL=$AUTH_SERVICE_URL \
    --set-env-vars GOOGLE_PROJECT_ID=$PROJECT_ID \
    --set-env-vars GOOGLE_BUCKET_NAME=dat510-group20-testbucket \
    --set-env-vars GOOGLE_REGION=$REGION \
    --set-env-vars TRANSCODER_LOCATION=$REGION \
    --set-secrets DATABASE_URL=upload-database-url:latest \
    --set-secrets JWT_SECRET=jwt-secret:latest \
    --memory 1Gi \
    --cpu 2 \
    --max-instances 10 \
    --timeout 900 \
    --concurrency 80 \
    --quiet

UPLOAD_SERVICE_URL=$(gcloud run services describe upload-service --region=$REGION --format='value(status.url)')
echo -e "${GREEN}✓ Upload Service deployed at: $UPLOAD_SERVICE_URL${NC}"

cd ../..

# Configure CORS for Cloud Storage
print_section "Configuring Cloud Storage CORS"

cat > /tmp/cors-config.json << EOF
[
  {
    "origin": ["$AUTH_SERVICE_URL", "$UPLOAD_SERVICE_URL", "https://storage.googleapis.com"],
    "method": ["GET", "HEAD", "OPTIONS"],
    "responseHeader": ["Content-Type", "Content-Length", "Content-Range", "Range"],
    "maxAgeSeconds": 3600
  }
]
EOF

gcloud storage buckets update gs://dat510-group20-testbucket --cors-file=/tmp/cors-config.json
echo -e "${GREEN}✓ CORS configured for Cloud Storage${NC}"

# Summary
print_section "Deployment Complete! 🎉"

echo ""
echo -e "${GREEN}Your services are now live:${NC}"
echo ""
echo -e "Auth Service:    ${GREEN}$AUTH_SERVICE_URL${NC}"
echo -e "Upload Service:  ${GREEN}$UPLOAD_SERVICE_URL${NC}"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo "1. Update OAuth redirect URLs in Google/Microsoft consoles"
echo "   - Google: $AUTH_SERVICE_URL/api/v1/auth/google/callback"
echo "   - Microsoft: $AUTH_SERVICE_URL/api/v1/auth/microsoft/callback"
echo ""
echo "2. Update frontend configuration in frontend/src/config/api.js:"
echo "   AUTH_SERVICE_URL: '$AUTH_SERVICE_URL'"
echo "   UPLOAD_SERVICE_URL: '$UPLOAD_SERVICE_URL'"
echo ""
echo "3. Build and deploy frontend:"
echo "   cd frontend && npm run build"
echo "   gsutil -m rsync -r dist gs://videotube-frontend"
echo ""
echo -e "${GREEN}View logs:${NC}"
echo "  gcloud run logs read auth-service --region=$REGION"
echo "  gcloud run logs read upload-service --region=$REGION"
echo ""
echo -e "${GREEN}Deployment script completed successfully!${NC}"

