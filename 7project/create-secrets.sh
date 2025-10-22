#!/bin/bash

# Create Secrets in GCP Secret Manager
# Run this script to create all required secrets interactively

set -e

PROJECT_ID="dat-515-475115"

echo "╔═══════════════════════════════════════════════╗"
echo "║   Create GCP Secrets for VideoTube           ║"
echo "╚═══════════════════════════════════════════════╝"
echo ""

gcloud config set project $PROJECT_ID

create_secret() {
    local secret_name=$1
    local prompt=$2
    local is_password=$3

    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "Creating: $secret_name"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

    if gcloud secrets describe $secret_name --quiet 2>/dev/null; then
        echo "⚠️  Secret '$secret_name' already exists."
        read -p "Do you want to update it? (y/n): " update
        if [ "$update" != "y" ]; then
            echo "Skipping..."
            return
        fi
    fi

    echo "$prompt"
    if [ "$is_password" = "true" ]; then
        read -s secret_value
        echo "" # newline after hidden input
    else
        read secret_value
    fi

    if [ -z "$secret_value" ]; then
        echo "❌ Empty value, skipping..."
        return
    fi

    if gcloud secrets describe $secret_name --quiet 2>/dev/null; then
        echo -n "$secret_value" | gcloud secrets versions add $secret_name --data-file=-
        echo "✅ Updated: $secret_name"
    else
        echo -n "$secret_value" | gcloud secrets create $secret_name --data-file=-
        echo "✅ Created: $secret_name"
    fi
}

echo ""
echo "This script will create secrets in GCP Secret Manager."
echo "These will be mapped to environment variables in your services:"
echo ""
echo "  Secret Manager Name     →  Environment Variable"
echo "  ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "  jwt-secret              →  JWT_SECRET"
echo "  google-client-id        →  GOOGLE_CLIENT_ID"
echo "  google-client-secret    →  GOOGLE_CLIENT_SECRET"
echo "  microsoft-client-id     →  MICROSOFT_CLIENT_ID"
echo "  microsoft-client-secret →  MICROSOFT_CLIENT_SECRET"
echo "  sendgrid-api-key        →  SENDGRID_API_KEY"
echo ""
read -p "Press Enter to continue..."

# Required secrets
create_secret "jwt-secret" "Enter JWT Secret (min 32 characters, used to sign tokens):" "true"
create_secret "google-client-id" "Enter Google OAuth Client ID:" "false"
create_secret "google-client-secret" "Enter Google OAuth Client Secret:" "true"
create_secret "microsoft-client-id" "Enter Microsoft OAuth Client ID:" "false"
create_secret "microsoft-client-secret" "Enter Microsoft OAuth Client Secret:" "true"

# Optional secrets
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Optional: Email Service (SendGrid)"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
read -p "Do you want to configure SendGrid? (y/n): " use_sendgrid
if [ "$use_sendgrid" = "y" ]; then
    create_secret "sendgrid-api-key" "Enter SendGrid API Key:" "true"
else
    # Create empty secret so Cloud Run doesn't fail
    if ! gcloud secrets describe sendgrid-api-key --quiet 2>/dev/null; then
        echo -n "" | gcloud secrets create sendgrid-api-key --data-file=-
        echo "✅ Created empty sendgrid-api-key"
    fi
fi

echo ""
echo "╔═══════════════════════════════════════════════╗"
echo "║   ✅ All Secrets Created Successfully!        ║"
echo "╚═══════════════════════════════════════════════╝"
echo ""
echo "Verify secrets:"
echo "  gcloud secrets list"
echo ""
echo "View a secret (not the value):"
echo "  gcloud secrets describe jwt-secret"
echo ""
echo "Grant access to Cloud Run service account:"
echo "  gcloud projects add-iam-policy-binding $PROJECT_ID \\"
echo "    --member='serviceAccount:SERVICE_ACCOUNT@$PROJECT_ID.iam.gserviceaccount.com' \\"
echo "    --role='roles/secretmanager.secretAccessor'"
echo ""
echo "Next step: Configure GitHub repository secrets and push to deploy!"

