# Quick Start - Deploy to GCP in 15 Minutes

## Prerequisites Checklist

- [ ] Google Cloud account with billing enabled
- [ ] `gcloud` CLI installed ([Download here](https://cloud.google.com/sdk/docs/install))
- [ ] Docker installed and running
- [ ] You're in the project directory

## One-Command Deployment

```bash
cd /Users/bebs/dat515-2025/Group-20/7project
./deploy-to-gcp.sh
```

The script will prompt you for:
1. Database passwords (2x)
2. JWT secret
3. Google OAuth credentials
4. Microsoft OAuth credentials
5. SendGrid API key (optional)

## Manual Deployment (Step by Step)

If you prefer to do it manually, follow these commands:

### 1. Set Up Project

```bash
export PROJECT_ID="dat-515-475115"
export REGION="us-central1"

gcloud config set project $PROJECT_ID
gcloud config set run/region $REGION
```

### 2. Enable APIs

```bash
gcloud services enable run.googleapis.com sqladmin.googleapis.com \
    secretmanager.googleapis.com cloudbuild.googleapis.com \
    storage.googleapis.com transcoder.googleapis.com
```

### 3. Create Databases

```bash
# Auth database
gcloud sql instances create auth-db \
    --database-version=POSTGRES_15 \
    --tier=db-f1-micro \
    --region=$REGION

gcloud sql databases create auth_db --instance=auth-db
gcloud sql users create auth_user --instance=auth-db --password=YOUR_PASSWORD

# Upload database
gcloud sql instances create upload-db \
    --database-version=POSTGRES_15 \
    --tier=db-f1-micro \
    --region=$REGION

gcloud sql databases create upload_db --instance=upload-db
gcloud sql users create upload_user --instance=upload-db --password=YOUR_PASSWORD
```

### 4. Create Secrets

```bash
echo -n "your-jwt-secret" | gcloud secrets create jwt-secret --data-file=-
echo -n "postgresql://auth_user:PASSWORD@/auth_db?host=/cloudsql/$PROJECT_ID:$REGION:auth-db" | \
    gcloud secrets create auth-database-url --data-file=-
echo -n "postgresql://upload_user:PASSWORD@/upload_db?host=/cloudsql/$PROJECT_ID:$REGION:upload-db" | \
    gcloud secrets create upload-database-url --data-file=-
```

### 5. Deploy Auth Service

```bash
cd services/auth-service
gcloud builds submit --tag gcr.io/$PROJECT_ID/auth-service:latest

gcloud run deploy auth-service \
    --image gcr.io/$PROJECT_ID/auth-service:latest \
    --allow-unauthenticated \
    --add-cloudsql-instances $PROJECT_ID:$REGION:auth-db \
    --set-secrets DATABASE_URL=auth-database-url:latest,JWT_SECRET=jwt-secret:latest \
    --memory 512Mi
```

### 6. Deploy Upload Service

```bash
cd ../upload-service
gcloud builds submit --tag gcr.io/$PROJECT_ID/upload-service:latest

gcloud run deploy upload-service \
    --image gcr.io/$PROJECT_ID/upload-service:latest \
    --allow-unauthenticated \
    --add-cloudsql-instances $PROJECT_ID:$REGION:upload-db \
    --set-secrets DATABASE_URL=upload-database-url:latest,JWT_SECRET=jwt-secret:latest \
    --memory 1Gi
```

### 7. Get Your URLs

```bash
gcloud run services describe auth-service --format='value(status.url)'
gcloud run services describe upload-service --format='value(status.url)'
```

## After Deployment

1. **Update OAuth Redirect URLs**
   - Go to Google Cloud Console → APIs & Services → Credentials
   - Update redirect URI to: `https://YOUR-AUTH-URL/api/v1/auth/google/callback`

2. **Update Frontend Config**
   - Edit `frontend/src/config/api.js`
   - Replace localhost URLs with your Cloud Run URLs

3. **Deploy Frontend**
   ```bash
   cd frontend
   npm run build
   gsutil mb gs://YOUR-BUCKET-NAME
   gsutil -m rsync -r dist gs://YOUR-BUCKET-NAME
   gsutil iam ch allUsers:objectViewer gs://YOUR-BUCKET-NAME
   ```

## Troubleshooting

**Service won't start?**
```bash
gcloud run logs read SERVICE-NAME --limit=50
```

**Can't connect to database?**
- Check Cloud SQL instance is running
- Verify connection string in secrets
- Ensure Cloud SQL Admin API is enabled

**Out of quota?**
- Cloud Run has generous free tier
- Check quotas in GCP Console

## Cost Estimate

- Cloud Run: ~$0-10/month (generous free tier)
- Cloud SQL (f1-micro): ~$15-20/month
- Cloud Storage: ~$1-2/month
- **Total: ~$20-30/month for low traffic**

## Support

Need help? Check:
- Full guide: `DEPLOYMENT_GUIDE.md`
- GCP Documentation: https://cloud.google.com/docs
- Stack Overflow: Tag with `google-cloud-run`

