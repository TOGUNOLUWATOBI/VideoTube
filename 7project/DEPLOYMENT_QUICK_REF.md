# Quick Reference - GitHub Actions Deployment

## First Time Setup (15 minutes)

### 1. Run Infrastructure Setup
```bash
cd /Users/bebs/dat515-2025/Group-20/7project
./setup-gcp-infrastructure.sh
```

### 2. Add GCP Secrets
```bash
echo -n "your-jwt-secret-32-chars-min" | gcloud secrets create jwt-secret --data-file=-
echo -n "GOOGLE_CLIENT_ID" | gcloud secrets create google-client-id --data-file=-
echo -n "GOOGLE_CLIENT_SECRET" | gcloud secrets create google-client-secret --data-file=-
echo -n "MS_CLIENT_ID" | gcloud secrets create microsoft-client-id --data-file=-
echo -n "MS_CLIENT_SECRET" | gcloud secrets create microsoft-client-secret --data-file=-
```

### 3. Add GitHub Secrets

Go to: **Repository → Settings → Secrets → Actions**

| Secret Name | Value |
|------------|-------|
| `GCP_SERVICE_ACCOUNT_KEY` | Contents of `github-actions-key.json` |
| `DOCKER_USERNAME` | Your Docker Hub username |
| `DOCKER_PASSWORD` | Docker Hub access token |

### 4. Deploy
```bash
git add .
git commit -m "Deploy to GCP"
git push origin main
```

---

## Service URLs

After deployment, get URLs:
```bash
gcloud run services describe auth-service --region=us-central1 --format='value(status.url)'
gcloud run services describe upload-service --region=us-central1 --format='value(status.url)'
```

Frontend: `https://storage.googleapis.com/videotube-frontend-prod/index.html`

---

## Update OAuth Redirects

**Google**: https://console.cloud.google.com/apis/credentials
- Add: `https://YOUR-AUTH-URL/api/v1/auth/google/callback`

**Microsoft**: https://portal.azure.com → App registrations
- Add: `https://YOUR-AUTH-URL/api/v1/auth/microsoft/callback`

---

## Common Commands

```bash
# View logs
gcloud run logs read auth-service --region=us-central1 --limit=50

# Update secret
echo -n "new-value" | gcloud secrets versions add SECRET_NAME --data-file=-

# Manual redeploy
gcloud run services update auth-service --region=us-central1

# List revisions
gcloud run revisions list --service=auth-service --region=us-central1

# Check service status
gcloud run services describe auth-service --region=us-central1
```

---

## Troubleshooting

**Build fails?**
- Check GitHub Actions logs
- Test Docker build locally

**Deployment fails?**
- Verify GitHub secrets are set
- Check service account has correct permissions

**Service won't start?**
- View Cloud Run logs
- Verify secrets exist in Secret Manager

**Frontend not loading?**
- Check bucket CORS configuration
- Verify bucket is public

---

## Cost Estimate

- Cloud Run: $0-10/month
- Cloud SQL: $30-40/month
- Storage: $1-2/month
- **Total: ~$35-50/month**

---

## Architecture

```
GitHub Push → GitHub Actions
              ↓
         Build Docker Images
              ↓
         Push to Docker Hub
              ↓
         Deploy to Cloud Run
              ↓
    Auth Service (port 8080) ──→ Cloud SQL (auth-db)
    Upload Service (port 8080) ──→ Cloud SQL (upload-db)
              ↓
         Deploy Frontend
              ↓
    Cloud Storage Bucket (public)
```

---

## Monitoring

- **GitHub Actions**: Repository → Actions tab
- **GCP Console**: https://console.cloud.google.com/run
- **Logs**: `gcloud run logs tail SERVICE_NAME --region=us-central1`
- **Metrics**: GCP Console → Cloud Run → Service → Metrics

---

For detailed instructions, see `GITHUB_ACTIONS_GUIDE.md`

