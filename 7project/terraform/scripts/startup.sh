#!/bin/bash

# Startup script for the application server
# This script installs Docker, Docker Compose, and sets up the environment

set -e

echo "Starting setup script..."

# Update package list
apt-get update

# Install required packages
apt-get install -y \
    apt-transport-https \
    ca-certificates \
    curl \
    gnupg \
    lsb-release \
    git \
    unzip \
    jq

# Install Docker
echo "Installing Docker..."
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh
rm get-docker.sh

# Start and enable Docker service
systemctl start docker
systemctl enable docker

# Install Docker Compose
echo "Installing Docker Compose..."
DOCKER_COMPOSE_VERSION="2.24.5"
curl -L "https://github.com/docker/compose/releases/download/v${DOCKER_COMPOSE_VERSION}/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
chmod +x /usr/local/bin/docker-compose

# Create docker group and add default user
groupadd -f docker
usermod -aG docker ubuntu || true

# Install Google Cloud SDK (if not already installed)
echo "Installing Google Cloud SDK..."
echo "deb [signed-by=/usr/share/keyrings/cloud.google.gpg] https://packages.cloud.google.com/apt cloud-sdk main" | tee -a /etc/apt/sources.list.d/google-cloud-sdk.list
curl https://packages.cloud.google.com/apt/doc/apt-key.gpg | apt-key --keyring /usr/share/keyrings/cloud.google.gpg add -
apt-get update
apt-get install -y google-cloud-sdk

# Create application directory
mkdir -p /opt/app
chown -R ubuntu:ubuntu /opt/app

# Create a helper script to fetch secrets
cat > /usr/local/bin/get-secret.sh << 'EOF'
#!/bin/bash
# Helper script to fetch secrets from Google Secret Manager
# Usage: get-secret.sh <secret-id>

SECRET_ID=$1
PROJECT_ID=$(curl -s "http://metadata.google.internal/computeMetadata/v1/project/project-id" -H "Metadata-Flavor: Google")

gcloud secrets versions access latest --secret="$SECRET_ID" --project="$PROJECT_ID"
EOF

chmod +x /usr/local/bin/get-secret.sh

# Create deployment info script
cat > /opt/app/deployment-info.sh << 'EOF'
#!/bin/bash

echo "======================================"
echo "Application Deployment Information"
echo "======================================"
echo ""

# Get instance information
EXTERNAL_IP=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/instance/network-interfaces/0/access-configs/0/external-ip)
INTERNAL_IP=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/instance/network-interfaces/0/network-ip)
PROJECT_ID=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/project/project-id)
ZONE=$(curl -s -H "Metadata-Flavor: Google" http://metadata.google.internal/computeMetadata/v1/instance/zone | cut -d'/' -f4)

echo "Project ID:    $PROJECT_ID"
echo "Zone:          $ZONE"
echo "External IP:   $EXTERNAL_IP"
echo "Internal IP:   $INTERNAL_IP"
echo ""
echo "Application URLs:"
echo "  Frontend:       http://$EXTERNAL_IP"
echo "  Auth Service:   http://$EXTERNAL_IP:8080"
echo "  Upload Service: http://$EXTERNAL_IP:8081"
echo ""
echo "To deploy your application:"
echo "  1. Clone your repository to /opt/app"
echo "  2. Create secrets in Secret Manager"
echo "  3. Run: cd /opt/app/your-repo/7project && ./scripts/deploy.sh"
echo ""
echo "======================================"
EOF

chmod +x /opt/app/deployment-info.sh
chown ubuntu:ubuntu /opt/app/deployment-info.sh

# Add to ubuntu user's bashrc
cat >> /home/ubuntu/.bashrc << 'EOF'

# Show deployment info on login
if [ -f /opt/app/deployment-info.sh ]; then
    /opt/app/deployment-info.sh
fi
EOF

echo "Setup complete!"
echo "Docker version: $(docker --version)"
echo "Docker Compose version: $(docker-compose --version)"
echo "Application directory: /opt/app"
echo ""
echo "Next steps:"
echo "1. SSH to the instance"
echo "2. Clone your repository to /opt/app"
echo "3. Fetch secrets and create .env file"
echo "4. Run docker-compose up -d"
