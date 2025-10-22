# Secret Manager Reference Guide

## Understanding GCP Secret Manager

### Secret Names vs Environment Variables

GCP Secret Manager uses **lowercase with hyphens** for secret names, but your Go code uses **UPPERCASE with underscores** for environment variables.

Cloud Run automatically maps them using the `--set-secrets` flag:

```bash
--set-secrets JWT_SECRET=jwt-secret:latest
              ^^^^^^^^^^  ^^^^^^^^^^
              ENV VAR     SECRET NAME (in GCP)
```

## Required Secrets

Create these secrets in GCP Secret Manager:

| Secret Name in GCP | Maps to ENV Variable | Used By |
|-------------------|---------------------|---------|
| `jwt-secret` | `JWT_SECRET` | Both services (token signing) |
| `auth-database-url` | `DATABASE_URL` | Auth service (PostgreSQL connection) |
| `upload-database-url` | `DATABASE_URL` | Upload service (PostgreSQL connection) |
| `google-client-id` | `GOOGLE_CLIENT_ID` | Auth service (OAuth) |
| `google-client-secret` | `GOOGLE_CLIENT_SECRET` | Auth service (OAuth) |
| `microsoft-client-id` | `MICROSOFT_CLIENT_ID` | Auth service (OAuth) |
| `microsoft-client-secret` | `MICROSOFT_CLIENT_SECRET` | Auth service (OAuth) |
| `sendgrid-api-key` | `SENDGRID_API_KEY` | Auth service (Email) |

## Creating Secrets

### Method 1: Using the Script (Recommended)

```bash
cd /Users/bebs/dat515-2025/Group-20/7project
./create-secrets.sh
```

This interactive script will:
- Prompt you for each secret value
- Create or update secrets automatically
- Show you the mapping between secret names and environment variables

### Method 2: Manual Creation

#### Using `echo` and pipe (recommended for single-line secrets):

```bash
# The -n flag prevents adding a newline to your secret
echo -n "your-jwt-secret-min-32-characters-long" | \
    gcloud secrets create jwt-secret --data-file=-
```

The `--data-file=-` means "read the secret value from standard input (stdin)"

#### Using a file:

```bash
# Save secret to a file
echo -n "your-jwt-secret" > /tmp/jwt.txt

# Create secret from file
gcloud secrets create jwt-secret --data-file=/tmp/jwt.txt

# Clean up
rm /tmp/jwt.txt
```

#### Interactive (prompted for value):

```bash
# This will prompt you to paste the value
gcloud secrets create jwt-secret --data-file=-
# Paste your secret value and press Ctrl+D
```

## Complete Setup Commands

### 1. JWT Secret (32+ characters)

```bash
# Generate a random JWT secret
openssl rand -base64 32 | tr -d '\n' | \
    gcloud secrets create jwt-secret --data-file=-
```

### 2. Database URLs

These are created automatically by `setup-gcp-infrastructure.sh`, but if you need to create them manually:

```bash
# Auth database
echo -n "postgresql://auth_user:YOUR_PASSWORD@/auth_db?host=/cloudsql/dat-515-475115:us-central1:auth-db" | \
    gcloud secrets create auth-database-url --data-file=-

# Upload database
echo -n "postgresql://upload_user:YOUR_PASSWORD@/upload_db?host=/cloudsql/dat-515-475115:us-central1:upload-db" | \
    gcloud secrets create upload-database-url --data-file=-
```

### 3. OAuth Credentials

```bash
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
```

### 4. SendGrid (Optional)

```bash
echo -n "YOUR_SENDGRID_API_KEY" | \
    gcloud secrets create sendgrid-api-key --data-file=-
```

## Managing Secrets

### List all secrets

```bash
gcloud secrets list
```

### View secret metadata (not the value)

```bash
gcloud secrets describe jwt-secret
```

### View secret versions

```bash
gcloud secrets versions list jwt-secret
```

### Update a secret (add new version)

```bash
echo -n "new-secret-value" | \
    gcloud secrets versions add jwt-secret --data-file=-
```

### Access a secret value (be careful!)

```bash
# Get the latest version
gcloud secrets versions access latest --secret=jwt-secret

# Get a specific version
gcloud secrets versions access 1 --secret=jwt-secret
```

### Delete a secret

```bash
gcloud secrets delete jwt-secret
```

### Delete a specific version

```bash
gcloud secrets versions destroy 1 --secret=jwt-secret
```

## Granting Access to Secrets

### For Cloud Run services

```bash
# Get the service account used by Cloud Run
gcloud run services describe auth-service \
    --region=us-central1 \
    --format='value(spec.template.spec.serviceAccountName)'

# Grant access to all secrets
gcloud projects add-iam-policy-binding dat-515-475115 \
    --member='serviceAccount:SERVICE_ACCOUNT@dat-515-475115.iam.gserviceaccount.com' \
    --role='roles/secretmanager.secretAccessor'
```

### For specific secrets

```bash
gcloud secrets add-iam-policy-binding jwt-secret \
    --member='serviceAccount:SERVICE_ACCOUNT@dat-515-475115.iam.gserviceaccount.com' \
    --role='roles/secretmanager.secretAccessor'
```

## Troubleshooting

### Service can't access secret

**Error**: `Permission denied on secret`

**Solution**:
```bash
# Verify the service account has access
gcloud secrets get-iam-policy jwt-secret

# Grant access
gcloud secrets add-iam-policy-binding jwt-secret \
    --member='serviceAccount:YOUR_SERVICE_ACCOUNT' \
    --role='roles/secretmanager.secretAccessor'
```

### Wrong environment variable name

**Error**: Environment variable not found in your app

**Solution**: Check the mapping in Cloud Run:
```bash
gcloud run services describe auth-service \
    --region=us-central1 \
    --format=yaml | grep -A 10 secrets
```

The format should be:
```yaml
secrets:
- name: JWT_SECRET
  valueFrom:
    secretKeyRef:
      name: jwt-secret
      version: latest
```

### Secret has newline character

**Symptom**: Authentication fails, tokens invalid

**Solution**: Use `echo -n` (no newline) when creating secrets:
```bash
echo -n "value" | gcloud secrets create SECRET_NAME --data-file=-
#     ^^ Important!
```

## Best Practices

1. ✅ **Use descriptive secret names**: `jwt-secret`, not `secret1`
2. ✅ **Rotate secrets regularly**: Add new versions monthly
3. ✅ **Use `echo -n`**: Prevent newline characters
4. ✅ **Never commit secrets**: Use `.gitignore`
5. ✅ **Use Secret Manager**: Don't use environment variables directly
6. ✅ **Grant minimal permissions**: Only services that need access
7. ✅ **Audit secret access**: Enable audit logging
8. ✅ **Delete old versions**: Keep only 2-3 recent versions

## Security Notes

- ⚠️ Secrets are encrypted at rest and in transit
- ⚠️ Access is logged in Cloud Audit Logs
- ⚠️ Use IAM policies to control who can access secrets
- ⚠️ Never print secrets in logs or error messages
- ⚠️ Rotate JWT secrets if compromised
- ⚠️ Use separate secrets for dev/staging/production

## Quick Reference

```bash
# Create secret interactively
./create-secrets.sh

# Create from stdin
echo -n "value" | gcloud secrets create NAME --data-file=-

# Update secret
echo -n "new-value" | gcloud secrets versions add NAME --data-file=-

# List secrets
gcloud secrets list

# View secret (metadata only)
gcloud secrets describe NAME

# Access secret value (careful!)
gcloud secrets versions access latest --secret=NAME

# Delete secret
gcloud secrets delete NAME
```

## Next Steps

After creating secrets:
1. Run `./setup-gcp-infrastructure.sh` to set up databases
2. Configure GitHub repository secrets
3. Push to trigger GitHub Actions deployment
4. Verify secrets are injected: `gcloud run services describe SERVICE_NAME`

