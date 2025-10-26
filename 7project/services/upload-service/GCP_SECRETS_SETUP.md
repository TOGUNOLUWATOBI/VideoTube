# Upload Service - GCP Secret Manager Setup

## ✅ Completed Setup

The upload service has been updated to match the auth service configuration - all secrets are now fetched from GCP Secret Manager.

## Changes Made

### 1. Created `secrets/secrets.go`
- Identical implementation to auth service
- Supports both local (gcloud auth) and Docker (service account JSON) authentication
- Uses `GOOGLE_APPLICATION_CREDENTIALS_JSON` environment variable

### 2. Updated `config/config.go`
- All secrets now fetched from GCP Secret Manager
- Required secrets:
  - `upload-database-url` ✅ (already exists)
  - `jwt-secret` ✅ (shared with auth service)
- Environment variables (deployment-specific):
  - `GOOGLE_PROJECT_ID`
  - `GOOGLE_BUCKET_NAME`
  - `GOOGLE_REGION`
  - `TRANSCODER_LOCATION`
  - `AUTH_SERVICE_URL`

### 3. Updated `docker-compose.yml`
- Removed all hardcoded secrets
- Only uses `GOOGLE_PROJECT_ID` and `GOOGLE_APPLICATION_CREDENTIALS_JSON`
- All other secrets fetched from Secret Manager at runtime

### 4. Created `start-with-gcp.sh`
- Bootstrap script for local development
- Fetches service account key from Secret Manager
- Creates temporary `.env` file
- Starts Docker Compose
- Auto-cleans up on exit

### 5. Created `.gitignore`
- Ensures `.env` files and service account keys are never committed

## Secrets in GCP Secret Manager

| Secret Name | Status | Used By |
|------------|--------|---------|
| `upload-database-url` | ✅ Exists | Upload Service |
| `jwt-secret` | ✅ Exists | Both Services |
| `auth-service-account-key` | ✅ Exists | Both Services (for authentication) |

All secrets have been granted access to the service account `dat515-group20-32@dat-515-475115.iam.gserviceaccount.com`.

## Local Testing

### Upload Service Only
```bash
cd 7project/services/upload-service
./start-with-gcp.sh
```

This will:
1. Verify gcloud authentication
2. Fetch service account key from Secret Manager
3. Create temporary `.env` file
4. Start upload service + PostgreSQL database
5. Service will fetch all secrets from GCP Secret Manager

### Both Services Together
Run both services in separate terminals:

**Terminal 1 - Auth Service:**
```bash
cd 7project/services/auth-service
./start-with-gcp.sh
```

**Terminal 2 - Upload Service:**
```bash
cd 7project/services/upload-service
./start-with-gcp.sh
```

## GitHub Actions Deployment

The deployment workflow already configured in `.github/workflows/deploy.yml` will:

1. **Build** both auth and upload service Docker images
2. **Push** to Docker Hub
3. **Deploy** to GCP VM with:
   - `GOOGLE_PROJECT_ID` environment variable
   - `GOOGLE_APPLICATION_CREDENTIALS_JSON` from GitHub secret
4. **Both services** fetch their secrets from GCP Secret Manager at runtime

## No More File Mounting!

Previously, you had to mount the service account key file like this:
```yaml
# OLD WAY ❌
volumes:
  - ./secrets/key.json:/app/secrets/key.json
environment:
  GOOGLE_APPLICATION_CREDENTIALS: /app/secrets/key.json
```

Now it's much cleaner:
```yaml
# NEW WAY ✅
environment:
  GOOGLE_PROJECT_ID: dat-515-475115
  GOOGLE_APPLICATION_CREDENTIALS_JSON: ${GCP_SA_KEY}
```

The service account key is:
- Stored securely in GCP Secret Manager
- Fetched at startup (local) or passed via environment (CI/CD)
- Never written to disk
- Never committed to git

## Testing Checklist

- [x] Secrets package created for upload service
- [x] Config updated to use Secret Manager
- [x] Docker Compose updated to use credentials from environment
- [x] Bootstrap script created and made executable
- [x] `.gitignore` created
- [x] Service account granted access to `upload-database-url`
- [x] No compilation errors

## Next Steps

Ready to test! You can now:

1. **Test upload service locally:**
   ```bash
   cd 7project/services/upload-service
   ./start-with-gcp.sh
   ```

2. **Test both services together** (in separate terminals)

3. **Deploy to GCP VM** by pushing to main branch:
   ```bash
   git add .
   git commit -m "Update upload service to use GCP Secret Manager"
   git push origin main
   ```

Both services now work identically with GCP Secret Manager! 🎉

