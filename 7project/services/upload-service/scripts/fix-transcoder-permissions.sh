#!/usr/bin/env zsh
set -euo pipefail

# fix-transcoder-permissions.sh
# Grant the Google Transcoder service account access to your GCS bucket

echo "=== Fixing Transcoder Permissions ==="
echo ""

# Get project number from the error message or gcloud
PROJECT_NUMBER="107027342695"  # From your error message
BUCKET_NAME="dat510-group20-testbucket"  # From your error message

echo "Project Number: $PROJECT_NUMBER"
echo "Bucket: gs://$BUCKET_NAME"
echo ""

# The Transcoder service account (from your error)
TRANSCODER_SA="service-${PROJECT_NUMBER}@gcp-sa-transcoder.iam.gserviceaccount.com"

echo "Transcoder Service Account: $TRANSCODER_SA"
echo ""

# Grant the Transcoder service account permissions on the bucket
echo "🔧 Granting permissions to Transcoder service account..."
echo ""

# Option 1: Grant Storage Object Viewer (read) and Creator (write) roles
echo "Granting Storage Object Viewer (read access)..."
gsutil iam ch serviceAccount:${TRANSCODER_SA}:objectViewer gs://${BUCKET_NAME}

echo "Granting Storage Object Creator (write access for output)..."
gsutil iam ch serviceAccount:${TRANSCODER_SA}:objectCreator gs://${BUCKET_NAME}

echo ""
echo "✅ Permissions granted!"
echo ""

# Verify permissions
echo "📋 Current bucket permissions:"
gsutil iam get gs://${BUCKET_NAME} | grep -A 2 "gcp-sa-transcoder" || echo "Checking permissions..."

echo ""
echo "=== Next Steps ==="
echo "1. Try uploading another video"
echo "2. The transcoding job should now succeed"
echo "3. Check the job status in: https://console.cloud.google.com/transcoder"
echo ""

