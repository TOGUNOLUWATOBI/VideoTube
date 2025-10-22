# GCP Deployment Guide - VideoTube Application

This guide will walk you through deploying your VideoTube application to Google Cloud Platform using:
- **Cloud Run** for hosting backend services (auth-service, upload-service)
- **Cloud SQL** for PostgreSQL databases
- **Cloud Storage** for video storage
- **Secret Manager** for secure configuration
- **Cloud Storage** for hosting the frontend (static site)

## Prerequisites

- Google Cloud Platform account
- GCP Project created: `dat-515-475115`
- `gcloud` CLI installed and authenticated
- Docker installed locally

## Architecture Overview

```
Frontend (Cloud Storage + CDN)
    ↓
Auth Service (Cloud Run) → Cloud SQL (PostgreSQL)
    ↓
Upload Service (Cloud Run) → Cloud SQL (PostgreSQL)
    ↓
Cloud Storage (Video Storage) + Transcoder API
```

---

## Step 1: Set Up GCP Project and Enable APIs

```bash
# Set your project
export PROJECT_ID="dat-515-475115"
gcloud config set project $PROJECT_ID

# Enable required APIs
gcloud services enable \
    run.googleapis.com \
    sqladmin.googleapis.com \
    secretmanager.googleapis.com \
    cloudbuild.googleapis.com \
    storage.googleapis.com \
    transcoder.googleapis.com \
    vpcaccess.googleapis.com \
    compute.googleapis.com

# Set default region
export REGION="us-central1"
gcloud config set run/region $REGION
```

---

## Step 2: Create Cloud SQL Instances

### Create Auth Service Database

```bash
# Create Cloud SQL instance for auth service
gcloud sql instances create auth-db \
    --database-version=POSTGRES_15 \
    --tier=db-f1-micro \
    --region=$REGION \
    --root-password=CHANGE_THIS_PASSWORD \
    --database-flags=max_connections=100

# Create the database
gcloud sql databases create auth_db --instance=auth-db

# Create user
gcloud sql users create auth_user \
    --instance=auth-db \
    --password=CHANGE_THIS_PASSWORD
```

### Create Upload Service Database

```bash
# Create Cloud SQL instance for upload service
gcloud sql instances create upload-db \
    --database-version=POSTGRES_15 \
    --tier=db-f1-micro \
    --region=$REGION \
    --root-password=CHANGE_THIS_PASSWORD \
    --database-flags=max_connections=100

# Create the database
gcloud sql databases create upload_db --instance=upload-db

# Create user
gcloud sql users create upload_user \
    --instance=upload-db \
    --password=CHANGE_THIS_PASSWORD
```

**Note**: Save these database passwords securely!

---

## Step 3: Create and Configure Secrets in Secret Manager

```bash
# JWT Secret
echo -n "your-super-secure-jwt-secret-key-min-32-chars" | \
    gcloud secrets create jwt-secret --data-file=-

# Database URLs
echo -n "postgresql://auth_user:CHANGE_THIS_PASSWORD@/auth_db?host=/cloudsql/dat-515-475115:us-central1:auth-db" | \
    gcloud secrets create auth-database-url --data-file=-

echo -n "postgresql://upload_user:CHANGE_THIS_PASSWORD@/upload_db?host=/cloudsql/dat-515-475115:us-central1:upload-db" | \
    gcloud secrets create upload-database-url --data-file=-

# Google OAuth Credentials (replace with your actual values)
echo -n "YOUR_GOOGLE_CLIENT_ID" | \
    gcloud secrets create google-client-id --data-file=-

echo -n "YOUR_GOOGLE_CLIENT_SECRET" | \
    gcloud secrets create google-client-secret --data-file=-

# Microsoft OAuth Credentials (replace with your actual values)
echo -n "YOUR_MICROSOFT_CLIENT_ID" | \
    gcloud secrets create microsoft-client-id --data-file=-

echo -n "YOUR_MICROSOFT_CLIENT_SECRET" | \
    gcloud secrets create microsoft-client-secret --data-file=-

# SendGrid API Key (if using)
echo -n "YOUR_SENDGRID_API_KEY" | \
    gcloud secrets create sendgrid-api-key --data-file=-
```

---

## Step 4: Build and Push Docker Images

### Auth Service

```bash
cd /Users/bebs/dat515-2025/Group-20/7project/services/auth-service

# Build and push to Google Container Registry
gcloud builds submit --tag gcr.io/$PROJECT_ID/auth-service:latest

# Or use Artifact Registry (recommended)
gcloud builds submit --tag us-central1-docker.pkg.dev/$PROJECT_ID/videotube/auth-service:latest
```

### Upload Service

```bash
cd /Users/bebs/dat515-2025/Group-20/7project/services/upload-service

# Build and push
gcloud builds submit --tag gcr.io/$PROJECT_ID/upload-service:latest

# Or use Artifact Registry
gcloud builds submit --tag us-central1-docker.pkg.dev/$PROJECT_ID/videotube/upload-service:latest
```

---

## Step 5: Deploy Auth Service to Cloud Run

```bash
gcloud run deploy auth-service \
    --image gcr.io/$PROJECT_ID/auth-service:latest \
    --platform managed \
    --region $REGION \
    --allow-unauthenticated \
    --add-cloudsql-instances dat-515-475115:us-central1:auth-db \
    --set-env-vars PORT=8080 \
    --set-secrets DATABASE_URL=auth-database-url:latest \
    --set-secrets JWT_SECRET=jwt-secret:latest \
    --set-secrets GOOGLE_CLIENT_ID=google-client-id:latest \
    --set-secrets GOOGLE_CLIENT_SECRET=google-client-secret:latest \
    --set-secrets MICROSOFT_CLIENT_ID=microsoft-client-id:latest \
    --set-secrets MICROSOFT_CLIENT_SECRET=microsoft-client-secret:latest \
    --set-secrets SENDGRID_API_KEY=sendgrid-api-key:latest \
    --set-env-vars SENDGRID_FROM=noreply@videotube.app \
    --memory 512Mi \
    --cpu 1 \
    --max-instances 10 \
    --timeout 300
```

**Note the URL** that's output - it will be something like: `https://auth-service-xxxxx-uc.a.run.app`

---

## Step 6: Update OAuth Redirect URLs

After deploying auth-service, you need to update:

1. **Google Cloud Console** → OAuth 2.0 Client IDs:
   - Add `https://YOUR-AUTH-SERVICE-URL.run.app/api/v1/auth/google/callback`
   
2. **Microsoft Azure Portal** → App Registrations:
   - Add `https://YOUR-AUTH-SERVICE-URL.run.app/api/v1/auth/microsoft/callback`

3. **Update secrets with new URLs**:

```bash
export AUTH_SERVICE_URL="https://auth-service-xxxxx-uc.a.run.app"

echo -n "$AUTH_SERVICE_URL/api/v1/auth/google/callback" | \
    gcloud secrets versions add google-redirect-url --data-file=-

echo -n "$AUTH_SERVICE_URL/api/v1/auth/microsoft/callback" | \
    gcloud secrets versions add microsoft-redirect-url --data-file=-
```

---

## Step 7: Deploy Upload Service to Cloud Run

```bash
# Get the auth service URL
export AUTH_SERVICE_URL=$(gcloud run services describe auth-service --region=$REGION --format='value(status.url)')

gcloud run deploy upload-service \
    --image gcr.io/$PROJECT_ID/upload-service:latest \
    --platform managed \
    --region $REGION \
    --allow-unauthenticated \
    --add-cloudsql-instances dat-515-475115:us-central1:upload-db \
    --set-env-vars PORT=8080 \
    --set-env-vars AUTH_SERVICE_URL=$AUTH_SERVICE_URL \
    --set-env-vars GOOGLE_PROJECT_ID=dat-515-475115 \
    --set-env-vars GOOGLE_BUCKET_NAME=dat510-group20-testbucket \
    --set-env-vars GOOGLE_REGION=us-central1 \
    --set-env-vars TRANSCODER_LOCATION=us-central1 \
    --set-secrets DATABASE_URL=upload-database-url:latest \
    --set-secrets JWT_SECRET=jwt-secret:latest \
    --memory 1Gi \
    --cpu 2 \
    --max-instances 10 \
    --timeout 900 \
    --concurrency 80
```

**Note**: The upload service URL will be output.

---

## Step 8: Configure Cloud Storage CORS for Frontend

Update the CORS configuration to allow your frontend domain:

```bash
# Create a CORS configuration file
cat > cors-config.json << EOF
[
  {
    "origin": ["https://YOUR-FRONTEND-DOMAIN.com", "https://storage.googleapis.com"],
    "method": ["GET", "HEAD", "OPTIONS"],
    "responseHeader": ["Content-Type", "Content-Length", "Content-Range", "Range"],
    "maxAgeSeconds": 3600
  }
]
EOF

# Apply CORS configuration
gcloud storage buckets update gs://dat510-group20-testbucket --cors-file=cors-config.json
```

---

## Step 9: Deploy Frontend to Cloud Storage

```bash
cd /Users/bebs/dat515-2025/Group-20/7project/frontend

# Update API endpoints in src/config/api.js with your Cloud Run URLs
# Then build the frontend
npm run build

# Create a bucket for the frontend
gsutil mb -p $PROJECT_ID -c STANDARD -l $REGION gs://videotube-frontend

# Upload the built files
gsutil -m rsync -r dist gs://videotube-frontend

# Make the bucket public
gsutil iam ch allUsers:objectViewer gs://videotube-frontend

# Enable website hosting
gsutil web set -m index.html -e index.html gs://videotube-frontend

# (Optional) Set up Cloud CDN for better performance
gcloud compute backend-buckets create videotube-frontend-backend \
    --gcs-bucket-name=videotube-frontend \
    --enable-cdn
```

Your frontend will be accessible at:
`https://storage.googleapis.com/videotube-frontend/index.html`

---

## Step 10: Set Up Custom Domain (Optional)

### For Backend Services:

```bash
# Map custom domain to Cloud Run
gcloud run domain-mappings create --service auth-service --domain api.yourdomain.com
gcloud run domain-mappings create --service upload-service --domain upload.yourdomain.com
```

### For Frontend:

1. Create a Load Balancer in GCP Console
2. Point to the Cloud Storage backend
3. Configure your domain's DNS

---

## Step 11: Configure Service Account Permissions

```bash
# Get the default Compute Engine service account
export SERVICE_ACCOUNT=$(gcloud iam service-accounts list \
    --filter="email~compute@developer.gserviceaccount.com" \
    --format="value(email)")

# Grant necessary permissions
gcloud projects add-iam-policy-binding $PROJECT_ID \
    --member="serviceAccount:$SERVICE_ACCOUNT" \
    --role="roles/cloudsql.client"

gcloud projects add-iam-policy-binding $PROJECT_ID \
    --member="serviceAccount:$SERVICE_ACCOUNT" \
    --role="roles/secretmanager.secretAccessor"

gcloud projects add-iam-policy-binding $PROJECT_ID \
    --member="serviceAccount:$SERVICE_ACCOUNT" \
    --role="roles/storage.objectAdmin"

gcloud projects add-iam-policy-binding $PROJECT_ID \
    --member="serviceAccount:$SERVICE_ACCOUNT" \
    --role="roles/transcoder.admin"
```

---

## Step 12: Update Frontend Configuration

Edit `/Users/bebs/dat515-2025/Group-20/7project/frontend/src/config/api.js`:

```javascript
const API_CONFIG = {
  AUTH_SERVICE_URL: 'https://auth-service-xxxxx-uc.a.run.app',
  UPLOAD_SERVICE_URL: 'https://upload-service-xxxxx-uc.a.run.app',
  VIDEO_SERVICE_URL: 'https://video-service-xxxxx-uc.a.run.app',
};
```

---

## Step 13: Testing Your Deployment

```bash
# Test auth service
curl https://YOUR-AUTH-SERVICE-URL.run.app/api/v1/auth/healthz

# Test upload service
curl https://YOUR-UPLOAD-SERVICE-URL.run.app/api/v1/upload/healthz

# Open frontend
open https://storage.googleapis.com/videotube-frontend/index.html
```

---

## Monitoring and Logs

```bash
# View logs for auth service
gcloud run logs read auth-service --region=$REGION --limit=50

# View logs for upload service
gcloud run logs read upload-service --region=$REGION --limit=50

# Monitor in Cloud Console
# Go to: Cloud Run → Select Service → Logs/Metrics tabs
```

---

## Cost Optimization Tips

1. **Cloud Run**: Free tier includes 2 million requests/month
2. **Cloud SQL**: Use `db-f1-micro` for dev/testing (can upgrade later)
3. **Cloud Storage**: First 5GB is free
4. **Secret Manager**: First 6 secret versions are free

---

## Estimated Monthly Costs (Low Traffic)

- Cloud Run (2 services): $0-10
- Cloud SQL (2 instances, f1-micro): $15-20
- Cloud Storage (50GB): $1-2
- Secret Manager: $0
- **Total**: ~$20-30/month for low traffic

---

## Troubleshooting

### Service won't start:
```bash
gcloud run logs read SERVICE_NAME --region=$REGION --limit=100
```

### Database connection issues:
- Verify Cloud SQL instance name in connection string
- Check that Cloud SQL API is enabled
- Ensure service account has `cloudsql.client` role

### Secret access issues:
- Verify secrets exist: `gcloud secrets list`
- Check service account has `secretmanager.secretAccessor` role

---

## Updating Services

```bash
# Rebuild and redeploy
cd /path/to/service
gcloud builds submit --tag gcr.io/$PROJECT_ID/SERVICE_NAME:latest
gcloud run deploy SERVICE_NAME --image gcr.io/$PROJECT_ID/SERVICE_NAME:latest --region=$REGION
```

---

## Security Best Practices

1. ✅ Use Secret Manager for all sensitive data
2. ✅ Enable Cloud Armor for DDoS protection
3. ✅ Use Identity-Aware Proxy (IAP) for admin endpoints
4. ✅ Enable VPC for service-to-service communication
5. ✅ Regularly rotate secrets and credentials
6. ✅ Enable Cloud Audit Logs
7. ✅ Set up alerts for unusual activity

---

## Next Steps

1. Set up CI/CD pipeline using Cloud Build
2. Configure custom domains
3. Set up monitoring and alerting
4. Implement backup strategy for databases
5. Configure auto-scaling policies
6. Set up staging environment

