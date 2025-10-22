# GitHub Actions CI/CD Deployment Guide

## Overview

This guide shows you how to set up automated deployment to GCP using GitHub Actions. Your workflow will:

1. ✅ Build Docker images for auth and upload services
2. ✅ Push images to Docker Hub
3. ✅ Deploy to Google Cloud Run
4. ✅ Configure networking for public access
5. ✅ Deploy frontend to Cloud Storage

---

## Prerequisites

- [ ] GitHub repository with your code
- [ ] Docker Hub account
- [ ] GCP Project: `dat-515-475115`
- [ ] `gcloud` CLI installed locally

---

## Part 1: Set Up GCP Infrastructure (One-Time Setup)

### Step 1: Run Infrastructure Setup Script

```bash
cd /Users/bebs/dat515-2025/Group-20/7project
./setup-gcp-infrastructure.sh
```

This script will:
- Enable all required GCP APIs
- Create PostgreSQL databases (auth-db, upload-db)
- Set up networking (Static IP, VPC Connector, Security Policy)
- Create service account for GitHub Actions
- Configure Cloud Storage buckets
- Generate service account key (`github-actions-key.json`)

**⚠️ IMPORTANT**: Save the `github-actions-key.json` file - you'll need it for GitHub Secrets.

### Step 2: Add Secrets to GCP Secret Manager

```bash
# JWT Secret (min 32 characters)
echo -n "your-super-secure-jwt-secret-key-min-32-chars" | \
    gcloud secrets create jwt-secret --data-file=-

# Google OAuth
echo -n "YOUR_GOOGLE_CLIENT_ID" | \
    gcloud secrets create google-client-id --data-file=-

echo -n "YOUR_GOOGLE_CLIENT_SECRET" | \
    gcloud secrets create google-client-secret --data-file=-

# Microsoft OAuth
echo -n "YOUR_MICROSOFT_CLIENT_ID" | \
    gcloud secrets create microsoft-client-id --data-file=-

echo -n "YOUR_MICROSOFT_CLIENT_SECRET" | \
    gcloud secrets create microsoft-client-secret --data-file=-

# SendGrid (optional)
echo -n "YOUR_SENDGRID_API_KEY" | \
    gcloud secrets create sendgrid-api-key --data-file=-
```

---

## Part 2: Configure GitHub Repository

### Step 1: Add Repository Secrets

Go to your GitHub repository → Settings → Secrets and variables → Actions → New repository secret

Add these secrets:

1. **`GCP_SERVICE_ACCOUNT_KEY`**
   - Copy the entire contents of `github-actions-key.json`
   ```bash
   cat github-actions-key.json | pbcopy  # macOS
   ```

2. **`DOCKER_USERNAME`**
   - Your Docker Hub username

3. **`DOCKER_PASSWORD`**
   - Your Docker Hub access token
   - Get it from: https://hub.docker.com/settings/security
   - Click "New Access Token"

### Step 2: Create GitHub Actions Workflow

The workflow file is already created at:
`.github/workflows/deploy.yml`

This file defines the complete CI/CD pipeline.

---

## Part 3: Configure Docker Hub

### Step 1: Create Docker Hub Repositories

Go to https://hub.docker.com and create two repositories:

1. `videotube-auth` (public or private)
2. `videotube-upload` (public or private)

Or use CLI:
```bash
# Login to Docker Hub
docker login

# Repositories will be created automatically on first push
```

---

## Part 4: First Deployment

### Step 1: Push to GitHub

```bash
cd /Users/bebs/dat515-2025/Group-20
git add .
git commit -m "Add GitHub Actions CI/CD pipeline"
git push origin main
```

### Step 2: Monitor Deployment

1. Go to GitHub → Your Repository → Actions tab
2. Click on the running workflow
3. Watch the deployment progress

The workflow has 3 jobs:
- **build-and-push**: Builds Docker images (~5-10 min)
- **deploy-to-gcp**: Deploys to Cloud Run (~3-5 min)
- **deploy-frontend**: Builds and deploys frontend (~2-3 min)

### Step 3: Get Your Service URLs

After deployment completes:
1. Check the "Deployment Summary" in the workflow
2. Or run:
   ```bash
   gcloud run services describe auth-service --region=us-central1 --format='value(status.url)'
   gcloud run services describe upload-service --region=us-central1 --format='value(status.url)'
   ```

---

## Part 5: Configure OAuth Redirect URLs

### Google OAuth Console

1. Go to https://console.cloud.google.com/apis/credentials
2. Select your OAuth 2.0 Client ID
3. Add Authorized redirect URIs:
   ```
   https://YOUR-AUTH-SERVICE-URL.run.app/api/v1/auth/google/callback
   ```

### Microsoft Azure Portal

1. Go to https://portal.azure.com
2. Navigate to App registrations → Your app
3. Go to Authentication → Add a platform → Web
4. Add Redirect URI:
   ```
   https://YOUR-AUTH-SERVICE-URL.run.app/api/v1/auth/microsoft/callback
   ```

---

## Part 6: Set Up Custom Domain (Optional)

### Using Cloud Load Balancer

```bash
# Reserve a static IP (already done in setup script)
STATIC_IP=$(gcloud compute addresses describe videotube-ip --global --format='value(address)')

# Create Load Balancer backend for auth service
gcloud compute backend-services create auth-backend \
    --global \
    --load-balancing-scheme=EXTERNAL_MANAGED \
    --protocol=HTTPS

# Add Cloud Run service as backend
gcloud compute backend-services add-backend auth-backend \
    --global \
    --network-endpoint-group=auth-neg \
    --network-endpoint-group-region=us-central1

# Create URL map
gcloud compute url-maps create videotube-lb \
    --default-service auth-backend

# Create HTTPS proxy (requires SSL certificate)
gcloud compute target-https-proxies create videotube-proxy \
    --url-map=videotube-lb \
    --ssl-certificates=YOUR-SSL-CERT

# Create forwarding rule
gcloud compute forwarding-rules create videotube-https \
    --global \
    --target-https-proxy=videotube-proxy \
    --address=videotube-ip \
    --ports=443
```

### Update DNS

Point your domain to the static IP:
```
A Record: api.yourdomain.com → YOUR_STATIC_IP
A Record: upload.yourdomain.com → YOUR_STATIC_IP
CNAME: www.yourdomain.com → videotube-frontend-prod.storage.googleapis.com
```

---

## Part 7: Monitoring & Logs

### View Logs in GitHub Actions

- Go to Actions tab → Select workflow run → View logs

### View Logs in GCP

```bash
# Auth service logs
gcloud run logs read auth-service --region=us-central1 --limit=50

# Upload service logs
gcloud run logs read upload-service --region=us-central1 --limit=50

# Real-time logs
gcloud run logs tail auth-service --region=us-central1
```

### Monitoring Dashboard

1. Go to https://console.cloud.google.com/run
2. Click on a service
3. Go to "Metrics" or "Logs" tab

---

## Workflow Triggers

The GitHub Actions workflow runs on:

1. **Push to `main` branch** - Full deployment
2. **Push to `production` branch** - Full deployment
3. **Manual trigger** - Go to Actions → Deploy to GCP → Run workflow

---

## Updating Services

### Code Changes

Just push to GitHub:
```bash
git add .
git commit -m "Your changes"
git push origin main
```

GitHub Actions will automatically:
1. Build new Docker images
2. Push to Docker Hub
3. Deploy to Cloud Run
4. Update frontend

### Environment Variables

Update secrets in GCP Secret Manager:
```bash
echo -n "new-value" | gcloud secrets versions add SECRET_NAME --data-file=-
```

Then redeploy:
```bash
# Manual redeploy trigger
gcloud run services update auth-service --region=us-central1
```

---

## Networking Configuration

### Public Access

Your services are publicly accessible at:
- Auth: `https://auth-service-xxxxx-uc.a.run.app`
- Upload: `https://upload-service-xxxxx-uc.a.run.app`
- Frontend: `https://storage.googleapis.com/videotube-frontend-prod/index.html`

### Security Features Enabled

✅ **HTTPS by default** - Cloud Run provides SSL
✅ **DDoS protection** - Cloud Armor security policy
✅ **Rate limiting** - 100 requests/min per IP
✅ **IAM authentication** - Service-to-service calls secured
✅ **Private databases** - Cloud SQL only accessible via Cloud SQL Proxy
✅ **CORS configured** - Only your domains allowed

### Firewall Rules

Cloud Run automatically manages:
- Ingress control (allow all, internal only, or VPC)
- Egress control (private or public)
- Service-to-service authentication

---

## Cost Optimization

### Cloud Run

- **Free tier**: 2 million requests/month
- **Min instances**: Set to 0 (scales to zero when not used)
- **Max instances**: Set to 10 (prevents runaway costs)

### Cloud SQL

- **Tier**: db-f1-micro (~$15/month)
- **Upgrade later**: Can upgrade to db-g1-small if needed

### Cloud Storage

- **Standard class**: Good for frequently accessed files
- **Free tier**: First 5GB/month

### Estimate Monthly Costs

- Cloud Run (2 services): $0-10
- Cloud SQL (2 instances): $30-40
- Cloud Storage (50GB): $1-2
- Load Balancer (optional): $18-25
- **Total**: $50-75/month

---

## Troubleshooting

### Build Fails

Check Docker build logs:
```bash
# Test build locally
cd 7project/services/auth-service
docker build -t test .
```

### Deployment Fails

Check service account permissions:
```bash
gcloud projects get-iam-policy dat-515-475115 \
    --flatten="bindings[].members" \
    --filter="bindings.members:github-actions@*"
```

### Service Won't Start

View logs:
```bash
gcloud run logs read SERVICE_NAME --region=us-central1 --limit=100
```

Common issues:
- Missing secrets
- Database connection string incorrect
- Environment variables not set

### Frontend Not Loading

Check CORS:
```bash
gcloud storage buckets describe gs://videotube-frontend-prod --format=json | jq .cors
```

---

## Rolling Back

### Rollback to Previous Revision

```bash
# List revisions
gcloud run revisions list --service=auth-service --region=us-central1

# Rollback to specific revision
gcloud run services update-traffic auth-service \
    --to-revisions=auth-service-00002-abc=100 \
    --region=us-central1
```

### Rollback via GitHub Actions

Revert the commit and push:
```bash
git revert HEAD
git push origin main
```

---

## Production Best Practices

1. ✅ Use separate `production` branch
2. ✅ Enable branch protection on `main`
3. ✅ Require pull request reviews
4. ✅ Set up staging environment
5. ✅ Monitor error rates and latency
6. ✅ Set up alerts for downtime
7. ✅ Backup databases regularly
8. ✅ Rotate secrets monthly
9. ✅ Review audit logs weekly
10. ✅ Keep dependencies updated

---

## Support & Resources

- **GCP Documentation**: https://cloud.google.com/run/docs
- **GitHub Actions**: https://docs.github.com/actions
- **Docker Hub**: https://docs.docker.com/docker-hub
- **Cloud Run Pricing**: https://cloud.google.com/run/pricing

---

## Summary Checklist

- [ ] Infrastructure setup complete (`setup-gcp-infrastructure.sh`)
- [ ] Secrets added to GCP Secret Manager
- [ ] GitHub repository secrets configured
- [ ] Docker Hub repositories created
- [ ] Workflow file committed (`.github/workflows/deploy.yml`)
- [ ] First deployment successful
- [ ] OAuth redirect URLs updated
- [ ] Frontend accessible
- [ ] Custom domain configured (optional)
- [ ] Monitoring set up

**🎉 Your application is now deployed with CI/CD!**

Every push to `main` will automatically deploy your changes to production.

