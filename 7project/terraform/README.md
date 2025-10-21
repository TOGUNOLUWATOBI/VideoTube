# Terraform Infrastructure for GCP

Simple GCP infrastructure setup with a single VM running all services via Docker.

## Architecture

- **Single Compute Instance**: Ubuntu 22.04 VM running Docker and Docker Compose
- **VPC Network**: Isolated network with custom subnet
- **Firewall Rules**: SSH (22), HTTP (80, 8080), HTTPS (443)
- **Service Account**: With permissions for Secret Manager, Storage, and Transcoder
- **Secret Manager**: Centralized secret management

## Prerequisites

1. **GCP Project**: Create a GCP project
2. **gcloud CLI**: Install and authenticate
   ```bash
   gcloud auth login
   gcloud config set project YOUR_PROJECT_ID
   ```
3. **Terraform**: Install Terraform >= 1.0

## Quick Start

### 1. Configure Variables

```bash
cp terraform.tfvars.example terraform.tfvars
```

Edit `terraform.tfvars` with your values:
```hcl
project_id = "your-gcp-project-id"
region     = "europe-north1"
zone       = "europe-north1-a"
environment = "dev"
machine_type = "e2-medium"
```

### 2. Initialize Terraform

```bash
terraform init
```

### 3. Plan Infrastructure

```bash
terraform plan
```

### 4. Deploy Infrastructure

```bash
terraform apply
```

This will create:
- VPC network and subnet
- Firewall rules
- Service account with IAM roles
- Compute instance with Docker installed
- Secret Manager secrets (empty, need to be populated)

### 5. Get Outputs

```bash
terraform output
```

You'll see:
- Instance external IP
- SSH command
- VPC and subnet names

## Managing Secrets

### Create Secret Values

```bash
# JWT Secret
echo -n "your-jwt-secret-key" | gcloud secrets versions add dev-jwt-secret --data-file=-

# Database Password
echo -n "your-db-password" | gcloud secrets versions add dev-db-password --data-file=-

# SMTP Password
echo -n "your-smtp-password" | gcloud secrets versions add dev-smtp-password --data-file=-

# Google OAuth Client Secret
echo -n "your-oauth-secret" | gcloud secrets versions add dev-google-oauth-client-secret --data-file=-
```

### Access Secrets on the VM

SSH to the instance:
```bash
terraform output ssh_command
# or
gcloud compute ssh dev-app-server --zone=europe-north1-a
```

Fetch a secret:
```bash
get-secret.sh dev-jwt-secret
```

## Deploying Your Application

### 1. SSH to the Instance

```bash
gcloud compute ssh dev-app-server --zone=europe-north1-a
```

### 2. Clone Your Repository

```bash
cd /opt/app
git clone https://github.com/your-repo/Group-20.git
cd Group-20/7project
```

### 3. Create Environment File

Create a `.env` file with your configuration:
```bash
# Fetch secrets and create .env
cat > .env << EOF
# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_NAME=appdb
DB_PASSWORD=$(get-secret.sh dev-db-password)

# JWT
JWT_SECRET=$(get-secret.sh dev-jwt-secret)

# Email
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=$(get-secret.sh dev-smtp-password)

# Google OAuth
GOOGLE_CLIENT_ID=your-client-id.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=$(get-secret.sh dev-google-oauth-client-secret)
GOOGLE_REDIRECT_URL=http://$(curl -s http://metadata.google.internal/computeMetadata/v1/instance/network-interfaces/0/access-configs/0/external-ip -H "Metadata-Flavor: Google")/api/v1/auth/oauth/google/callback

# Google Cloud
GOOGLE_PROJECT_ID=$(curl -s http://metadata.google.internal/computeMetadata/v1/project/project-id -H "Metadata-Flavor: Google")
GOOGLE_CREDENTIALS_PATH=/app/secrets/gcp-credentials.json
TRANSCODER_LOCATION=europe-north1

# Application
ENVIRONMENT=dev
EOF
```

### 4. Start Services with Docker Compose

```bash
docker-compose up -d
```

### 5. Check Logs

```bash
docker-compose logs -f
```

### 6. Access Your Application

Your services will be available at:
- Frontend: `http://<EXTERNAL_IP>`
- Auth Service: `http://<EXTERNAL_IP>:8080`
- Upload Service: `http://<EXTERNAL_IP>:8081`

## Updating Infrastructure

```bash
# Make changes to .tf files
terraform plan
terraform apply
```

## Destroying Infrastructure

⚠️ **Warning**: This will delete all resources including the VM and data!

```bash
terraform destroy
```

## Cost Optimization

- **e2-micro**: Free tier eligible (1 GB RAM) - minimal cost
- **e2-small**: ~$12/month (2 GB RAM)
- **e2-medium**: ~$24/month (4 GB RAM) - **recommended for dev**
- **e2-standard-2**: ~$49/month (8 GB RAM) - for production

Use committed use discounts for production to save ~30%.

## Firewall Rules

| Rule | Port | Source | Description |
|------|------|--------|-------------|
| SSH | 22 | Configurable | SSH access |
| HTTP | 80, 8080 | 0.0.0.0/0 | Web traffic |
| HTTPS | 443 | 0.0.0.0/0 | Secure web traffic |
| Internal | All | 10.0.0.0/16 | Internal VPC traffic |

## Troubleshooting

### Can't SSH to instance
```bash
# Check firewall rules
gcloud compute firewall-rules list

# Add your IP to allowed list
# Edit terraform.tfvars: allowed_ssh_ips = ["YOUR_IP/32"]
terraform apply
```

### Docker not running
```bash
sudo systemctl status docker
sudo systemctl start docker
```

### Can't access secrets
```bash
# Check service account permissions
gcloud projects get-iam-policy YOUR_PROJECT_ID \
  --flatten="bindings[].members" \
  --filter="bindings.members:serviceAccount:dev-app-server*"
```

### Out of disk space
```bash
# Check disk usage
df -h

# Clean up Docker
docker system prune -a
```

## Security Best Practices

1. **Restrict SSH access**: Update `allowed_ssh_ips` in terraform.tfvars to your IP
2. **Use HTTPS**: Set up SSL/TLS certificates (Let's Encrypt)
3. **Enable OS Login**: Already enabled via metadata
4. **Regular updates**: Keep OS and Docker updated
5. **Backup data**: Regular backups of important data
6. **Monitor logs**: Use Google Cloud Logging

## Next Steps

1. Set up domain name and DNS
2. Configure SSL/TLS certificates
3. Set up monitoring and alerting
4. Configure automated backups
5. Set up CI/CD pipeline
6. Add load balancer (when scaling)

