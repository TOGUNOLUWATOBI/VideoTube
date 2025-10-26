# GCP VM Deployment Guide

## Overview
Your services are deployed to a **GCP Compute Engine VM** with public IP access. This gives you full control over the server while maintaining all the benefits of GCP Secret Manager integration.

## GitHub Secrets Required

Make sure these secrets are configured in your GitHub repository (Settings → Secrets and variables → Actions):

| Secret Name | Description | Already Set? |
|------------|-------------|--------------|
| `GCP_SERVICE_ACCOUNT_KEY` | Service account JSON key | ✅ |
| `DOCKER_USERNAME` | Docker Hub username | ✅ |
| `DOCKER_PASSWORD` | Docker Hub password | ✅ |

## Deployment Flow

When you push to the `main` or `production` branch:

1. **Build Phase** 🔨
   - Builds Docker images for auth-service and upload-service
   - Pushes to Docker Hub with tags: `latest` and `<commit-sha>`
   - Uses build cache for faster builds

2. **VM Setup Phase** 🖥️
   - Creates a GCP Compute Engine VM (if it doesn't exist)
   - Instance: `videotube-services`
   - Zone: `us-central1-a`
   - Machine: `e2-medium` (2 vCPU, 4GB RAM)
   - OS: Ubuntu 22.04 LTS
   - Installs Docker and Docker Compose automatically

3. **Deployment Phase** 🚀
   - Creates firewall rules for ports 8081 and 8082
   - Copies docker-compose.yml and .env to the VM
   - Pulls latest Docker images
   - Starts services with docker-compose
   - Each service gets its own PostgreSQL database

4. **Frontend Phase** 🌐
   - Builds the React frontend with correct API URLs
   - Deploys to Google Cloud Storage
   - Makes it publicly accessible

## Your Service URLs

After deployment, you'll get:

### Backend Services (VM)
- **Auth Service**: `http://<EXTERNAL_IP>:8081`
- **Auth API Docs**: `http://<EXTERNAL_IP>:8081/swagger/index.html`
- **Upload Service**: `http://<EXTERNAL_IP>:8082`
- **Upload API Docs**: `http://<EXTERNAL_IP>:8082/swagger/index.html`

### Frontend (Cloud Storage)
- **Frontend URL**: `https://storage.googleapis.com/videotube-frontend-prod/index.html`

The external IP is dynamically retrieved and displayed in the GitHub Actions summary after each deployment.

## Architecture

```
┌─────────────────────────────────────────────────┐
│         GCP Compute Engine VM                    │
│         videotube-services                       │
│                                                  │
│  ┌──────────────┐      ┌──────────────┐        │
│  │ Auth Service │      │Upload Service│        │
│  │   :8081      │      │   :8082      │        │
│  └──────┬───────┘      └──────┬───────┘        │
│         │                     │                 │
│  ┌──────▼───────┐      ┌──────▼───────┐        │
│  │ PostgreSQL   │      │ PostgreSQL   │        │
│  │ (auth-db)    │      │ (upload-db)  │        │
│  └──────────────┘      └──────────────┘        │
│                                                  │
│  All secrets fetched from GCP Secret Manager ⬇️  │
└─────────────────────────────────────────────────┘
                    │
                    │ Public IP
                    │
            ┌───────▼────────┐
            │   Internet     │
            └────────────────┘
```

## Services Running on VM

### 1. Auth Service
- Port: 8081
- Database: `auth-db` (PostgreSQL 15)
- Secrets from GCP Secret Manager:
  - `auth-database-url`
  - `jwt-secret`
  - `google-client-id` & `google-client-secret`
  - `microsoft-client-id` & `microsoft-client-secret`
  - `sendgrid-api-key`

### 2. Upload Service
- Port: 8082
- Database: `upload-db` (PostgreSQL 15)
- Secrets from GCP Secret Manager:
  - `upload-database-url`
  - GCS bucket configuration
  - Transcoder settings

### 3. Databases
- Each service has its own isolated PostgreSQL database
- Data persists in Docker volumes (`auth_db_data`, `upload_db_data`)
- Automatic health checks ensure services start only when DB is ready

## Manual Deployment

Trigger a deployment manually:

1. Go to GitHub → Actions
2. Select "Deploy to GCP" workflow
3. Click "Run workflow"
4. Select branch (main or production)
5. Click "Run workflow" button

## SSH Access to VM

After deployment, SSH into your VM:

```bash
gcloud compute ssh videotube-services --zone=us-central1-a
```

### Useful Commands on VM

```bash
# View running containers
cd /opt/videotube
docker-compose ps

# View logs
docker-compose logs -f auth-service
docker-compose logs -f upload-service

# Restart a service
docker-compose restart auth-service

# View all logs
docker-compose logs -f

# Stop all services
docker-compose down

# Start all services
docker-compose up -d
```

## Updating Services

To deploy updates:

1. Make your code changes
2. Commit and push to `main` branch
3. GitHub Actions automatically:
   - Builds new Docker images
   - Pushes to Docker Hub
   - Deploys to the VM
   - Restarts services with zero-downtime

## Monitoring & Debugging

### Check Service Health

```bash
# Test auth service
curl http://<EXTERNAL_IP>:8081/api/v1/auth/healthz

# Test upload service
curl http://<EXTERNAL_IP>:8082/api/v1/upload/healthz
```

### View Deployment Logs

- Go to GitHub → Actions
- Click on the latest workflow run
- Each step shows detailed logs

### Common Issues

**Services not responding?**
```bash
# SSH into VM
gcloud compute ssh videotube-services --zone=us-central1-a

# Check container status
cd /opt/videotube
docker-compose ps

# Check logs
docker-compose logs auth-service
```

**Need to update secrets?**
- Update secrets in GCP Secret Manager
- Restart the affected service:
```bash
docker-compose restart auth-service
```

**Database issues?**
```bash
# Check database logs
docker-compose logs auth-db
docker-compose logs upload-db
```

## Cost Optimization

The VM configuration:
- **Machine Type**: e2-medium (~$25/month if running 24/7)
- **Boot Disk**: 30GB standard persistent disk (~$1.20/month)
- **Network**: Egress charges may apply

**To reduce costs:**
- Stop the VM when not in use: `gcloud compute instances stop videotube-services --zone=us-central1-a`
- The workflow automatically starts it on next deployment
- Consider using Cloud Scheduler to start/stop on a schedule

## Security Notes

✅ **What's secure:**
- Service account key stored in GitHub Secrets (encrypted)
- All app secrets fetched from GCP Secret Manager at runtime
- Firewall rules only allow specific ports
- Database passwords auto-generated on deployment
- No credentials committed to repository

⚠️ **Next steps for production:**
1. Set up a domain name
2. Add SSL/TLS certificate (Let's Encrypt)
3. Set up monitoring and alerting
4. Configure automatic backups for databases
5. Implement rate limiting
6. Add a load balancer for high availability

## Rollback

If something goes wrong:

1. **Quick rollback via GitHub:**
   - Go to Actions → Find the last successful deployment
   - Click "Re-run jobs"

2. **Manual rollback on VM:**
```bash
# Use a specific image version
docker pull <username>/videotube-auth:<commit-sha>
docker-compose down
# Edit docker-compose.yml to use the old tag
docker-compose up -d
```

## Next Steps

1. ✅ **Deployment configured** - Push to main to deploy
2. 📝 **Update OAuth URLs** - Use your VM's external IP in Google/Microsoft OAuth console
3. 🌐 **Get your external IP** - It's shown in GitHub Actions summary after deployment
4. 🔍 **Monitor logs** - Check GitHub Actions for deployment status
5. 🚀 **Test your APIs** - Visit `http://<IP>:8081/swagger/index.html`

Your services are now ready to deploy to GCP! Just push to the main branch and watch the magic happen. 🎉

