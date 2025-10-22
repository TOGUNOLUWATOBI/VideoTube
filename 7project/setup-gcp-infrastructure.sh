#!/bin/bash

# GCP Infrastructure Setup Script
# Run this ONCE to set up all GCP infrastructure before using GitHub Actions

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

PROJECT_ID="dat-515-475115"
REGION="us-central1"
ZONE="us-central1-a"

echo -e "${GREEN}╔═══════════════════════════════���══════════════╗${NC}"
echo -e "${GREEN}║   GCP Infrastructure Setup                   ║${NC}"
echo -e "${GREEN}║   Run this ONCE before GitHub Actions        ║${NC}"
echo -e "${GREEN}╚═══════════════════════════════════════���══════╝${NC}"
echo ""

print_section() {
    echo ""
    echo -e "${YELLOW}▶ $1${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
}

# Set project
print_section "Setting up GCP Project"
gcloud config set project $PROJECT_ID
gcloud config set run/region $REGION
echo -e "${GREEN}✓ Project: $PROJECT_ID${NC}"
echo -e "${GREEN}✓ Region: $REGION${NC}"

# Enable APIs
print_section "Enabling GCP APIs"
gcloud services enable \
    run.googleapis.com \
    sqladmin.googleapis.com \
    secretmanager.googleapis.com \
    cloudbuild.googleapis.com \
    storage.googleapis.com \
    transcoder.googleapis.com \
    vpcaccess.googleapis.com \
    compute.googleapis.com \
    cloudresourcemanager.googleapis.com \
    --quiet

echo -e "${GREEN}✓ All APIs enabled${NC}"

# Create Cloud SQL instances
print_section "Creating Cloud SQL Instances"

# Auth DB
if gcloud sql instances describe auth-db --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ auth-db exists${NC}"
else
    echo "Enter password for auth-db:"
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

    # Store connection string in Secret Manager
    echo -n "postgresql://auth_user:${AUTH_DB_PASSWORD}@/auth_db?host=/cloudsql/${PROJECT_ID}:${REGION}:auth-db" | \
        gcloud secrets create auth-database-url --data-file=-

    echo -e "${GREEN}✓ auth-db created${NC}"
fi

# Upload DB
if gcloud sql instances describe upload-db --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ upload-db exists${NC}"
else
    echo "Enter password for upload-db:"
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

    # Store connection string in Secret Manager
    echo -n "postgresql://upload_user:${UPLOAD_DB_PASSWORD}@/upload_db?host=/cloudsql/${PROJECT_ID}:${REGION}:upload-db" | \
        gcloud secrets create upload-database-url --data-file=-

    echo -e "${GREEN}✓ upload-db created${NC}"
fi

# Configure Networking
print_section "Configuring Networking for Public Access"

# Reserve static IP for Load Balancer (optional but recommended for production)
if gcloud compute addresses describe videotube-ip --global --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ Static IP already exists${NC}"
else
    gcloud compute addresses create videotube-ip \
        --global \
        --ip-version IPV4
    echo -e "${GREEN}✓ Static IP reserved${NC}"
fi

# Get the IP address
STATIC_IP=$(gcloud compute addresses describe videotube-ip --global --format='value(address)')
echo -e "${GREEN}Static IP: $STATIC_IP${NC}"

# Create VPC Connector for service-to-service communication (optional)
if gcloud compute networks vpc-access connectors describe videotube-connector \
    --region=$REGION --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ VPC Connector exists${NC}"
else
    echo "Creating VPC Connector (this takes ~5 minutes)..."
    gcloud compute networks vpc-access connectors create videotube-connector \
        --region=$REGION \
        --network=default \
        --range=10.8.0.0/28 \
        --min-instances=2 \
        --max-instances=3 \
        --machine-type=f1-micro \
        --quiet
    echo -e "${GREEN}✓ VPC Connector created${NC}"
fi

# Set up Cloud Armor for DDoS protection (optional but recommended)
if gcloud compute security-policies describe videotube-security-policy --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ Security policy exists${NC}"
else
    gcloud compute security-policies create videotube-security-policy \
        --description "Security policy for VideoTube" \
        --quiet

    # Add rate limiting rule (apply to all IPs)
    gcloud compute security-policies rules create 1000 \
        --security-policy videotube-security-policy \
        --action "throttle" \
        --src-ip-ranges="*" \
        --rate-limit-threshold-count=100 \
        --rate-limit-threshold-interval-sec=60 \
        --conform-action=allow \
        --exceed-action=deny-429 \
        --enforce-on-key=IP \
        --quiet

    echo -e "${GREEN}✓ Security policy created${NC}"
fi

# Configure Service Account Permissions
print_section "Configuring Service Account Permissions"

SERVICE_ACCOUNT="github-actions@${PROJECT_ID}.iam.gserviceaccount.com"

# Create service account if it doesn't exist
if gcloud iam service-accounts describe $SERVICE_ACCOUNT --quiet 2>/dev/null; then
    echo -e "${YELLOW}⚠ Service account exists${NC}"
else
    gcloud iam service-accounts create github-actions \
        --description="Service account for GitHub Actions CI/CD" \
        --display-name="GitHub Actions" \
        --quiet
    echo -e "${GREEN}✓ Service account created${NC}"
fi

# Grant necessary roles
echo "Granting IAM roles..."
for role in \
    "roles/run.admin" \
    "roles/cloudsql.client" \
    "roles/secretmanager.secretAccessor" \
    "roles/storage.admin" \
    "roles/transcoder.admin" \
    "roles/iam.serviceAccountUser" \
    "roles/cloudbuild.builds.builder"
do
    gcloud projects add-iam-policy-binding $PROJECT_ID \
        --member="serviceAccount:$SERVICE_ACCOUNT" \
        --role="$role" \
        --quiet 2>/dev/null || echo "Role $role already granted"
done

echo -e "${GREEN}✓ All permissions granted${NC}"

# Generate service account key
print_section "Generating Service Account Key"

KEY_FILE="github-actions-key.json"
if [ -f "$KEY_FILE" ]; then
    echo -e "${YELLOW}⚠ Key file exists, skipping...${NC}"
else
    gcloud iam service-accounts keys create $KEY_FILE \
        --iam-account=$SERVICE_ACCOUNT \
        --quiet
    echo -e "${GREEN}✓ Service account key saved to: $KEY_FILE${NC}"
    echo -e "${YELLOW}⚠ IMPORTANT: Add this key to GitHub Secrets as GCP_SERVICE_ACCOUNT_KEY${NC}"
fi

# Storage bucket setup
print_section "Configuring Cloud Storage"

# Ensure video bucket exists
if gsutil ls gs://dat510-group20-testbucket 2>/dev/null; then
    echo -e "${YELLOW}⚠ Video bucket exists${NC}"
else
    gsutil mb -p $PROJECT_ID -c STANDARD -l $REGION gs://dat510-group20-testbucket
    echo -e "${GREEN}✓ Video bucket created${NC}"
fi

# Set bucket permissions
gsutil iam ch allUsers:objectViewer gs://dat510-group20-testbucket

# Enable requester pays (optional)
# gsutil requesterpays set on gs://dat510-group20-testbucket

echo -e "${GREEN}✓ Storage configured${NC}"

# Summary
print_section "Infrastructure Setup Complete! ✅"

echo ""
echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━���━━━━━━━━━━━━━━━━${NC}"
echo -e "${GREEN}Setup Summary${NC}"
echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━���${NC}"
echo ""
echo "✓ Project ID: $PROJECT_ID"
echo "✓ Region: $REGION"
echo "✓ Static IP: $STATIC_IP"
echo "✓ Auth DB: auth-db (Cloud SQL)"
echo "✓ Upload DB: upload-db (Cloud SQL)"
echo "✓ Service Account: $SERVICE_ACCOUNT"
echo "✓ Video Bucket: gs://dat510-group20-testbucket"
echo ""
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}Next Steps${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo ""
echo "1. Add the following secrets to GitHub:"
echo "   - GCP_SERVICE_ACCOUNT_KEY (contents of $KEY_FILE)"
echo "   - DOCKER_USERNAME (your Docker Hub username)"
echo "   - DOCKER_PASSWORD (your Docker Hub token)"
echo ""
echo "2. Add secrets to GCP Secret Manager:"
echo "   - jwt-secret"
echo "   - google-client-id"
echo "   - google-client-secret"
echo "   - microsoft-client-id"
echo "   - microsoft-client-secret"
echo "   - sendgrid-api-key (optional)"
echo ""
echo "3. Update OAuth redirect URLs after first deployment:"
echo "   - Check GitHub Actions output for service URLs"
echo "   - Update Google OAuth console"
echo "   - Update Microsoft Azure portal"
echo ""
echo "4. Push to main branch to trigger deployment"
echo ""
echo -e "${GREEN}Infrastructure is ready for GitHub Actions! 🚀${NC}"
