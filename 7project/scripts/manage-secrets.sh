#!/bin/bash

# Helper script to manage secrets in Google Secret Manager
# Usage: ./manage-secrets.sh [create|update|get|list] [secret-name] [value]

set -e

ENVIRONMENT=${ENVIRONMENT:-dev}
ACTION=$1
SECRET_NAME=$2
SECRET_VALUE=$3

# Get project ID
if curl -s -f -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/project/project-id > /dev/null 2>&1; then
    PROJECT_ID=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/project/project-id)
else
    PROJECT_ID=$(gcloud config get-value project 2>/dev/null)
fi

if [ -z "$PROJECT_ID" ]; then
    echo "Error: Could not determine GCP project ID"
    exit 1
fi

FULL_SECRET_NAME="${ENVIRONMENT}-${SECRET_NAME}"

case $ACTION in
    create)
        if [ -z "$SECRET_NAME" ]; then
            echo "Usage: $0 create <secret-name> [value]"
            exit 1
        fi

        echo "Creating secret: $FULL_SECRET_NAME"

        # Create the secret
        gcloud secrets create "$FULL_SECRET_NAME" \
            --replication-policy="automatic" \
            --project="$PROJECT_ID" \
            --labels="environment=$ENVIRONMENT"

        # Add value if provided
        if [ -n "$SECRET_VALUE" ]; then
            echo -n "$SECRET_VALUE" | gcloud secrets versions add "$FULL_SECRET_NAME" \
                --data-file=- \
                --project="$PROJECT_ID"
            echo "✓ Secret created and value added"
        else
            echo "✓ Secret created (no value added yet)"
            echo "  Add value with: $0 update $SECRET_NAME <value>"
        fi
        ;;

    update)
        if [ -z "$SECRET_NAME" ] || [ -z "$SECRET_VALUE" ]; then
            echo "Usage: $0 update <secret-name> <value>"
            exit 1
        fi

        echo "Updating secret: $FULL_SECRET_NAME"
        echo -n "$SECRET_VALUE" | gcloud secrets versions add "$FULL_SECRET_NAME" \
            --data-file=- \
            --project="$PROJECT_ID"
        echo "✓ Secret updated"
        ;;

    get)
        if [ -z "$SECRET_NAME" ]; then
            echo "Usage: $0 get <secret-name>"
            exit 1
        fi

        gcloud secrets versions access latest \
            --secret="$FULL_SECRET_NAME" \
            --project="$PROJECT_ID"
        ;;

    list)
        echo "Secrets in project $PROJECT_ID (environment: $ENVIRONMENT):"
        gcloud secrets list \
            --filter="labels.environment=$ENVIRONMENT" \
            --project="$PROJECT_ID"
        ;;

    delete)
        if [ -z "$SECRET_NAME" ]; then
            echo "Usage: $0 delete <secret-name>"
            exit 1
        fi

        echo "Deleting secret: $FULL_SECRET_NAME"
        read -p "Are you sure? (y/N) " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            gcloud secrets delete "$FULL_SECRET_NAME" \
                --project="$PROJECT_ID"
            echo "✓ Secret deleted"
        else
            echo "Cancelled"
        fi
        ;;

    *)
        echo "Secret Manager Helper Script"
        echo ""
        echo "Usage: $0 <action> [options]"
        echo ""
        echo "Actions:"
        echo "  create <name> [value]  - Create a new secret"
        echo "  update <name> <value>  - Update a secret value"
        echo "  get <name>             - Get a secret value"
        echo "  list                   - List all secrets"
        echo "  delete <name>          - Delete a secret"
        echo ""
        echo "Environment: $ENVIRONMENT (set ENVIRONMENT variable to change)"
        echo "Project: $PROJECT_ID"
        echo ""
        echo "Examples:"
        echo "  $0 create jwt-secret"
        echo "  $0 update jwt-secret 'my-super-secret-key'"
        echo "  $0 get jwt-secret"
        echo "  $0 list"
        ;;
esac

