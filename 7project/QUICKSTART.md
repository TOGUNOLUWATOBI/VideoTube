# Quick Start Guide - GCP Deployment with Secret Manager

This guide will help you deploy your application to GCP with automatic secret management.

## Prerequisites

- GCP account with a project created
- `gcloud` CLI installed and authenticated
- Terraform installed (>= 1.0)

## Step 1: Deploy Infrastructure with Terraform

```bash
cd 7project/terraform

# Configure your project
cp terraform.tfvars.example terraform.tfvars
nano terraform.tfvars  # Edit with your GCP project ID

# Deploy infrastructure
terraform init
terraform plan
terraform apply
```

This creates:
- ✅ VPC network and subnet
- ✅ Firewall rules (SSH, HTTP, HTTPS)
- ✅ Compute instance with Docker pre-installed
- ✅ Service account with Secret Manager permissions
- ✅ Secret Manager secrets (empty, to be populated)

## Step 2: Add Secrets to Secret Manager

You can add secrets either locally or on the VM. Let's do it locally:

```bash
cd 7project

# Create and populate secrets
./scripts/manage-secrets.sh create jwt-secret
./scripts/manage-secrets.sh update jwt-secret "your-super-secret-jwt-key-at-least-32-characters-long"

./scripts/manage-secrets.sh create db-password
./scripts/manage-secrets.sh update db-password "your-secure-database-password"

./scripts/manage-secrets.sh create smtp-password
./scripts/manage-secrets.sh update smtp-password "your-gmail-app-specific-password"

./scripts/manage-secrets.sh create google-oauth-client-secret
./scripts/manage-secrets.sh update google-oauth-client-secret "your-google-oauth-client-secret"

# Verify secrets were created
./scripts/manage-secrets.sh list
```

## Step 3: SSH to Your Instance

Get the SSH command from Terraform:

```bash
cd terraform
terraform output ssh_command
```

Or manually:

```bash
gcloud compute ssh dev-app-server --zone=europe-north1-a
```

When you login, you'll see deployment information including your external IP.

## Step 4: Clone Your Repository

```bash
cd /opt/app
git clone https://github.com/your-org/Group-20.git
cd Group-20/7project
```

## Step 5: Configure Additional Environment Variables

Create or edit environment-specific values that aren't secrets:

```bash
# These should be set based on your Google Cloud Console setup
export SMTP_USER="your-email@gmail.com"
export GOOGLE_CLIENT_ID="your-client-id.apps.googleusercontent.com"
export STORAGE_BUCKET="your-project-id-uploads"
```

## Step 6: Deploy the Application

The deploy script does everything automatically:

```bash
./scripts/deploy.sh dev
```

This script will:
1. ✅ Fetch all secrets from Secret Manager
2. ✅ Create `.env` file with secrets and environment variables
3. ✅ Pull latest code from git
4. ✅ Build Docker images
5. ✅ Start all services (postgres, auth-service, upload-service, frontend)
6. ✅ Show service status and logs

## Step 7: Access Your Application

The deploy script will show you the URLs. Typically:

```
Frontend:       http://<EXTERNAL_IP>
Auth Service:   http://<EXTERNAL_IP>:8080
Upload Service: http://<EXTERNAL_IP>:8081
```

## How Secrets Work

### Two Ways to Use Secrets:

#### 1. Via Environment Variables (Recommended for Docker)
The `fetch-secrets.sh` script fetches secrets and creates a `.env` file that Docker Compose uses:

```bash
./scripts/fetch-secrets.sh dev
# Creates .env with:
# JWT_SECRET=<value-from-secret-manager>
# DB_PASSWORD=<value-from-secret-manager>
# etc.
```

#### 2. Via Go Code at Runtime (Optional)
Your Go services can also fetch secrets directly at runtime using the `config/secrets.go` package:

```go
// In your main.go
config, err := config.LoadConfigWithSecrets(context.Background())
```

This tries environment variables first, then falls back to Secret Manager if needed.

## Managing Your Deployment

### View Logs
```bash
docker-compose logs -f
docker-compose logs -f auth-service
docker-compose logs -f upload-service
```

### Restart Services
```bash
docker-compose restart
docker-compose restart auth-service
```

### Update Application
```bash
git pull
./scripts/deploy.sh dev
```

### Update Secrets
```bash
# Update a secret
./scripts/manage-secrets.sh update jwt-secret "new-secret-value"

# Redeploy to pick up new secrets
./scripts/deploy.sh dev
```

### Stop Services
```bash
docker-compose down
```

## Local Development (Without GCP)

For local development on your laptop:

```bash
cd 7project

# Copy example environment file
cp .env.example .env

# Edit with your local values
nano .env

# Start services
docker-compose up -d
```

Your services will use the `.env` file instead of Secret Manager.

## Troubleshooting

### Secrets not found
```bash
# Check if secrets exist
./scripts/manage-secrets.sh list

# Verify secret content
./scripts/manage-secrets.sh get jwt-secret
```

### Permission denied when accessing secrets
```bash
# Verify service account has correct permissions
gcloud projects get-iam-policy YOUR_PROJECT_ID \
  --flatten="bindings[].members" \
  --filter="bindings.members:serviceAccount:*app-server*"
```

### Docker containers failing to start
```bash
# Check logs
docker-compose logs

# Verify .env file exists and has values
cat .env

# Manually fetch secrets again
./scripts/fetch-secrets.sh dev
```

### Can't connect to database
```bash
# Check postgres container
docker-compose ps postgres
docker-compose logs postgres

# Verify DATABASE_URL is correct in .env
```

## Environment Structure

```
7project/
├── scripts/
│   ├── fetch-secrets.sh      # Fetch secrets from Secret Manager
│   ├── manage-secrets.sh     # Create/update/delete secrets
│   └── deploy.sh             # Full deployment script
├── services/
│   ├── auth-service/
│   │   └── config/
│   │       └── secrets.go    # Secret Manager integration
│   └── upload-service/
│       └── config/
│           └── secrets.go    # Secret Manager integration
├── docker-compose.yml        # All services configuration
└── .env                      # Auto-generated from secrets
```

## Security Best Practices

1. **Never commit `.env` files** - They're in .gitignore
2. **Rotate secrets regularly** - Use `manage-secrets.sh update`
3. **Use different secrets per environment** - dev vs prod
4. **Limit SSH access** - Update `allowed_ssh_ips` in terraform.tfvars
5. **Enable HTTPS** - Set up SSL certificates for production

## Next Steps

- [ ] Set up a domain name
- [ ] Configure SSL/TLS certificates
- [ ] Set up monitoring and logging
- [ ] Configure automated backups
- [ ] Set up CI/CD pipeline
- [ ] Add health checks and monitoring

## Cost Estimate

- **e2-medium instance**: ~$24/month
- **Network egress**: ~$0.12/GB (first 1GB free)
- **Secret Manager**: $0.06 per 10k accesses (minimal)
- **Total**: ~$25-30/month for development

For production, consider using committed use discounts for ~30% savings.

