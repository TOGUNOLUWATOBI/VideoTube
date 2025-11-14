# Upload Service - Transcoder Quick Setup Guide

## Overview
The upload service automatically transcodes uploaded videos into 4 qualities (1080p, 720p, 480p, 360p) using Google Cloud Transcoder API with a simple polling system (cron-like job that checks every 30 seconds).

## Prerequisites
- Google Cloud account with billing enabled
- `gcloud` CLI installed and authenticated
- Docker and Docker Compose installed

## Complete Setup from Scratch (10-15 Minutes)

### Step 1: Set Your Project Variables
```bash
# Set these to your values
export PROJECT_ID="dat-515-475115"
export PROJECT_NUMBER="107027342695"  # Get this after project is created
export BUCKET_NAME="dat510-group20-testbucket"
export SERVICE_ACCOUNT_NAME="upload-service-sa"
export REGION="us-central1"
```

### Step 2: Create/Set GCP Project
```bash
# If creating a new project (optional)
gcloud projects create $PROJECT_ID --name="DAT515 Group 20"

# Set the active project
gcloud config set project $PROJECT_ID

# Enable billing (must be done via console or with billing account ID)
# gcloud billing projects link $PROJECT_ID --billing-account=BILLING_ACCOUNT_ID

# Get your project number (needed for Transcoder SA)
export PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format="value(projectNumber)")
echo "Project Number: $PROJECT_NUMBER"
```

### Step 3: Enable Required APIs
```bash
# Enable all required APIs
gcloud services enable storage.googleapis.com
gcloud services enable transcoder.googleapis.com
gcloud services enable iam.googleapis.com
gcloud services enable cloudresourcemanager.googleapis.com

# Verify APIs are enabled
gcloud services list --enabled | grep -E "storage|transcoder|iam"
```

### Step 4: Create GCS Bucket
```bash
# Create the bucket
gsutil mb -l $REGION gs://$BUCKET_NAME

# Enable versioning (optional but recommended)
gsutil versioning set on gs://$BUCKET_NAME

# Set uniform bucket-level access (recommended for consistency)
gsutil uniformbucketlevelaccess set on gs://$BUCKET_NAME

# Verify bucket creation
gsutil ls -L -b gs://$BUCKET_NAME
```

### Step 5: Create Service Account
```bash
# Create the service account
gcloud iam service-accounts create $SERVICE_ACCOUNT_NAME \
  --display-name="Upload Service Account" \
  --description="Service account for video upload and transcoding operations"

# Get the full service account email
export SERVICE_ACCOUNT_EMAIL="${SERVICE_ACCOUNT_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"
echo "Service Account: $SERVICE_ACCOUNT_EMAIL"
```

### Step 6: Grant Service Account Permissions
```bash
# Grant Storage permissions (for uploading and managing videos)
gsutil iam ch serviceAccount:${SERVICE_ACCOUNT_EMAIL}:objectAdmin gs://${BUCKET_NAME}
gsutil iam ch serviceAccount:${SERVICE_ACCOUNT_EMAIL}:legacyBucketReader gs://${BUCKET_NAME}

# Grant Transcoder permissions at project level
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${SERVICE_ACCOUNT_EMAIL}" \
  --role="roles/transcoder.admin"

# Grant permission to view project (needed for some operations)
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:${SERVICE_ACCOUNT_EMAIL}" \
  --role="roles/viewer"

# Verify permissions
gcloud projects get-iam-policy $PROJECT_ID \
  --flatten="bindings[].members" \
  --filter="bindings.members:${SERVICE_ACCOUNT_EMAIL}"
```

### Step 7: Create and Download Service Account Key
```bash
# Create key file
gcloud iam service-accounts keys create upload-service-sa-key.json \
  --iam-account=$SERVICE_ACCOUNT_EMAIL

# Move to secrets directory (adjust path as needed)
mkdir -p ../secrets
mv upload-service-sa-key.json ../secrets/

echo "✅ Service account key saved to: ../secrets/upload-service-sa-key.json"
```

### Step 8: Grant Transcoder Service Account Permissions
```bash
# The Transcoder API uses its own service account that needs access to your bucket
export TRANSCODER_SA="service-${PROJECT_NUMBER}@gcp-sa-transcoder.iam.gserviceaccount.com"

# Grant read/write permissions to Transcoder service account
gsutil iam ch serviceAccount:${TRANSCODER_SA}:objectViewer gs://${BUCKET_NAME}
gsutil iam ch serviceAccount:${TRANSCODER_SA}:objectCreator gs://${BUCKET_NAME}

echo "✅ Transcoder service account configured: $TRANSCODER_SA"
```

### Step 9: Configure Environment Variables
Create or update your `.env` file:
```bash
GOOGLE_CLOUD_PROJECT_ID=dat-515-475115
GOOGLE_APPLICATION_CREDENTIALS=/secrets/upload-service-sa-key.json
GCS_BUCKET_NAME=dat510-group20-testbucket
TRANSCODER_LOCATION=us-central1
```

### Step 10: Start the Service
```bash
docker-compose up --build -d
```

### Step 11: Verify Setup
```bash
# Check service logs
docker-compose logs -f upload-service

# You should see:
# - "Connected to database"
# - "Job poller started (checking every 30 seconds)"
# - No permission errors
```

## Quick Setup (If Everything Already Exists)

If you already have a project, bucket, and service account set up:

### 1. Enable Transcoder API
```bash
gcloud services enable transcoder.googleapis.com
```

### 2. Grant Transcoder Permissions
```bash
# Set your variables
PROJECT_NUMBER="107027342695"
BUCKET_NAME="dat510-group20-testbucket"

# Grant permissions
TRANSCODER_SA="service-${PROJECT_NUMBER}@gcp-sa-transcoder.iam.gserviceaccount.com"
gsutil iam ch serviceAccount:${TRANSCODER_SA}:objectViewer gs://${BUCKET_NAME}
gsutil iam ch serviceAccount:${TRANSCODER_SA}:objectCreator gs://${BUCKET_NAME}
```

### 3. Start Service
```bash
docker-compose up --build -d
```

## How It Works

1. **Upload**: User uploads video → saved to GCS → transcoding job created
2. **Polling**: Background cron job checks job status every 30 seconds
3. **Complete**: When job finishes → generates signed URLs → marks video "ready"

## Getting Video URLs (Frontend)

### Endpoint: Get Stream URLs
```bash
GET /api/v1/upload/video/{video_id}/stream-urls
Authorization: Bearer {JWT_TOKEN}
```

**Response:**
```json
{
  "video_id": "abc-123",
  "title": "My Video",
  "status": "ready",
  "urls": {
    "hd_1080": "https://storage.googleapis.com/...",
    "hd_720": "https://storage.googleapis.com/...",
    "sd_480": "https://storage.googleapis.com/...",
    "sd_360": "https://storage.googleapis.com/..."
  },
  "expires_in": "24 hours"
}
```

**Why this endpoint?**
- Generates fresh signed URLs (24-hour expiration)
- URLs are valid and immediately playable
- Call this endpoint when user wants to watch a video

## Tracking Jobs in Google Console

**Web Console (Easiest):**
https://console.cloud.google.com/transcoder?project=YOUR_PROJECT_ID

**CLI:**
```bash
# List all jobs
gcloud transcoder jobs list --location=us-central1

# Watch specific job
gcloud transcoder jobs describe JOB_ID --location=us-central1
```

## The Polling System (Cron Job)

**How it works:**
- Runs in background (started automatically in `main.go`)
- Checks every 30 seconds for pending/running jobs
- Queries Google Transcoder API for status updates
- Updates database when jobs complete
- Generates URLs automatically

**No configuration needed** - it starts when the service starts.

**Logs to watch:**
```bash
docker-compose logs -f upload-service

# You'll see:
# "Job poller started (checking every 30 seconds)"
# "Polling 2 pending/running jobs..."
# "Job abc-123 status changed: running -> succeeded"
# "Video xyz is now ready with transcoded files"
```

## Testing the Complete Flow

1. **Upload a video:**
```bash
curl -X POST "http://localhost:8082/api/v1/upload/video" \
  -H "Authorization: Bearer YOUR_JWT" \
  -F "file=@test.mp4" \
  -F "title=Test Video"
```

2. **Wait 1-2 minutes** (or check logs for completion)

3. **Get stream URLs:**
```bash
curl "http://localhost:8082/api/v1/upload/video/VIDEO_ID/stream-urls" \
  -H "Authorization: Bearer YOUR_JWT"
```

4. **Use URLs in your frontend** - they're valid for 24 hours

## Troubleshooting

**Permission errors:**
- Run the `gsutil iam ch` commands above
- Verify in GCP Console → Storage → Bucket → Permissions

**Jobs stuck in pending:**
- Check logs: `docker-compose logs upload-service`
- Verify Transcoder API is enabled
- Check GCP quotas/billing

**URLs not working:**
- Use the `/stream-urls` endpoint (generates fresh signed URLs)
- Don't use URLs from the database directly (they may be expired)

## Cost (Approximate)
- 10-minute video × 4 qualities ≈ $1.05
- Storage: ~$0.02/GB/month
- Transcoder: $0.015-$0.06 per output minute depending on quality

## Architecture Summary
```
Upload → GCS → Create Transcoder Job
                      ↓
              Poller checks every 30s
                      ↓
              Job completes → Update DB
                      ↓
          Frontend calls /stream-urls
                      ↓
        Fresh signed URLs (24h validity)
```

**That's it!** No webhooks, no Pub/Sub, no complex messaging - just simple polling.
