#!/bin/bash

################################################################################
# GitHub Secrets Setup Script
# This interactive script helps you set up all required GitHub secrets
# for the VideoTube project CI/CD pipeline
################################################################################

set -e

# Color codes
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
MAGENTA='\033[0;35m'
NC='\033[0m' # No Color

# Configuration
PROJECT_ID="${GCP_PROJECT_ID:-dat-515-475115}"
GITHUB_REPO="dat515-2025/Group-20"
TEMP_DIR="/tmp/videotube-secrets-$$"

################################################################################
# Helper Functions
################################################################################

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[⚠]${NC} $1"
}

log_error() {
    echo -e "${RED}[✗]${NC} $1"
}

log_section() {
    echo ""
    echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${CYAN}${1}${NC}"
    echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
}

prompt_user() {
    local prompt="$1"
    local var_name="$2"
    local is_secret="${3:-false}"

    if [ "$is_secret" = "true" ]; then
        read -s -p "$(echo -e ${MAGENTA}${prompt}${NC})" $var_name
        echo ""
    else
        read -p "$(echo -e ${MAGENTA}${prompt}${NC})" $var_name
    fi
}

confirm_action() {
    local prompt="$1"
    read -p "$(echo -e ${YELLOW}${prompt} [y/N]: ${NC})" -r
    [[ $REPLY =~ ^[Yy]$ ]]
}

create_temp_dir() {
    mkdir -p "$TEMP_DIR"
    log_info "Using temporary directory: $TEMP_DIR"
}

cleanup_temp_dir() {
    if [ -d "$TEMP_DIR" ]; then
        rm -rf "$TEMP_DIR"
        log_info "Cleaned up temporary files"
    fi
}

################################################################################
# Pre-flight Checks
################################################################################

preflight_checks() {
    log_section "🔍 PRE-FLIGHT CHECKS"

    local all_good=true

    # Check for gh CLI
    if command -v gh &> /dev/null; then
        log_success "GitHub CLI (gh) is installed"

        # Check authentication
        if gh auth status &> /dev/null; then
            log_success "GitHub CLI is authenticated"
        else
            log_error "GitHub CLI is not authenticated"
            log_info "Run: gh auth login"
            all_good=false
        fi
    else
        log_error "GitHub CLI (gh) is not installed"
        log_info "Install from: https://cli.github.com/"
        all_good=false
    fi

    # Check for gcloud CLI
    if command -v gcloud &> /dev/null; then
        log_success "Google Cloud SDK (gcloud) is installed"

        # Check authentication
        if gcloud auth list --filter=status:ACTIVE --format="value(account)" &> /dev/null; then
            local active_account=$(gcloud auth list --filter=status:ACTIVE --format="value(account)" 2>/dev/null | head -n1)
            log_success "gcloud is authenticated as: $active_account"
        else
            log_error "gcloud is not authenticated"
            log_info "Run: gcloud auth login"
            all_good=false
        fi
    else
        log_warning "Google Cloud SDK (gcloud) is not installed"
        log_info "Install from: https://cloud.google.com/sdk/docs/install"
        log_info "Note: Only required if you want to fetch GCP credentials automatically"
    fi

    # Check for kubectl
    if command -v kubectl &> /dev/null; then
        log_success "kubectl is installed"
    else
        log_warning "kubectl is not installed"
        log_info "Note: Only required if you want to fetch kubeconfig automatically"
    fi

    # Check for base64
    if command -v base64 &> /dev/null; then
        log_success "base64 is installed"
    else
        log_error "base64 is not installed (required)"
        all_good=false
    fi

    if [ "$all_good" = false ]; then
        echo ""
        log_error "Some required tools are missing. Please install them and try again."
        exit 1
    fi

    log_success "All pre-flight checks passed!"
}

################################################################################
# GitHub Repository Selection
################################################################################

select_github_repo() {
    log_section "📦 GITHUB REPOSITORY"

    log_info "Current repository: $GITHUB_REPO"

    if confirm_action "Do you want to use a different repository?"; then
        prompt_user "Enter GitHub repository (owner/repo): " GITHUB_REPO false
    fi

    # Verify repository access
    log_info "Verifying access to repository..."
    if gh repo view "$GITHUB_REPO" &> /dev/null; then
        log_success "Repository found and accessible!"
    else
        log_error "Cannot access repository: $GITHUB_REPO"
        log_info "Make sure you have the correct permissions"
        exit 1
    fi
}

################################################################################
# Docker Hub Credentials
################################################################################

setup_docker_credentials() {
    log_section "🐳 DOCKER HUB CREDENTIALS"

    log_info "Docker Hub credentials are required to push images to your registry"
    echo ""

    # Check if secrets already exist
    local docker_username_exists=$(gh secret list -R "$GITHUB_REPO" 2>/dev/null | grep -c "DOCKER_USERNAME" || true)
    local docker_password_exists=$(gh secret list -R "$GITHUB_REPO" 2>/dev/null | grep -c "DOCKER_PASSWORD" || true)

    if [ "$docker_username_exists" -gt 0 ]; then
        log_warning "DOCKER_USERNAME already exists in GitHub secrets"
        if ! confirm_action "Do you want to update it?"; then
            log_info "Skipping DOCKER_USERNAME"
            return
        fi
    fi

    # Get Docker Hub username
    prompt_user "Enter your Docker Hub username: " DOCKER_USERNAME false

    # Get Docker Hub password/token
    echo -e "${MAGENTA}Enter your Docker Hub password or access token: ${NC}"
    echo -e "${YELLOW}Tip: It's recommended to use an access token instead of your password${NC}"
    echo -e "${YELLOW}Create one at: https://hub.docker.com/settings/security${NC}"
    prompt_user "Docker Hub password/token: " DOCKER_PASSWORD true

    # Set secrets
    echo "$DOCKER_USERNAME" | gh secret set DOCKER_USERNAME -R "$GITHUB_REPO"
    log_success "DOCKER_USERNAME set successfully"

    echo "$DOCKER_PASSWORD" | gh secret set DOCKER_PASSWORD -R "$GITHUB_REPO"
    log_success "DOCKER_PASSWORD set successfully"
}

################################################################################
# GCP Service Account Key
################################################################################

setup_gcp_credentials() {
    log_section "☁️  GCP SERVICE ACCOUNT KEY"

    log_info "GCP Service Account is required for accessing Google Cloud services"
    echo ""

    # Check if secret already exists
    local gcp_key_exists=$(gh secret list -R "$GITHUB_REPO" 2>/dev/null | grep -c "GCP_SERVICE_ACCOUNT_KEY" || true)

    if [ "$gcp_key_exists" -gt 0 ]; then
        log_warning "GCP_SERVICE_ACCOUNT_KEY already exists in GitHub secrets"
        if ! confirm_action "Do you want to update it?"; then
            log_info "Skipping GCP_SERVICE_ACCOUNT_KEY"
            return
        fi
    fi

    echo "Choose an option:"
    echo "  1) Fetch from existing service account (requires gcloud)"
    echo "  2) Create new service account and download key"
    echo "  3) Provide existing key file path"
    echo "  4) Skip"
    echo ""
    prompt_user "Enter choice [1-4]: " choice false

    case $choice in
        1)
            fetch_existing_service_account
            ;;
        2)
            create_new_service_account
            ;;
        3)
            provide_existing_key_file
            ;;
        4)
            log_info "Skipping GCP credentials"
            return
            ;;
        *)
            log_error "Invalid choice"
            return
            ;;
    esac
}

fetch_existing_service_account() {
    log_info "Fetching existing service accounts..."

    # Set project
    gcloud config set project "$PROJECT_ID" 2>/dev/null

    # List service accounts
    echo ""
    log_info "Available service accounts:"
    gcloud iam service-accounts list --format="table(email,displayName)"
    echo ""

    prompt_user "Enter service account email: " SA_EMAIL false

    # Create and download key
    local key_file="$TEMP_DIR/gcp-key.json"
    log_info "Creating new key for service account..."

    if gcloud iam service-accounts keys create "$key_file" \
        --iam-account="$SA_EMAIL" 2>/dev/null; then
        log_success "Service account key created"

        # Set as GitHub secret
        gh secret set GCP_SERVICE_ACCOUNT_KEY -R "$GITHUB_REPO" < "$key_file"
        log_success "GCP_SERVICE_ACCOUNT_KEY set successfully"
    else
        log_error "Failed to create service account key"
    fi
}

create_new_service_account() {
    log_info "Creating new service account..."

    # Set project
    gcloud config set project "$PROJECT_ID" 2>/dev/null

    prompt_user "Enter service account name (e.g., videotube-ci): " SA_NAME false
    SA_EMAIL="${SA_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"

    # Create service account
    if gcloud iam service-accounts create "$SA_NAME" \
        --display-name="VideoTube CI/CD" \
        --description="Service account for VideoTube CI/CD pipeline" 2>/dev/null; then
        log_success "Service account created: $SA_EMAIL"
    else
        log_warning "Service account might already exist"
    fi

    # Grant necessary roles
    log_info "Granting necessary IAM roles..."
    local roles=(
        "roles/storage.admin"
        "roles/transcoder.admin"
        "roles/secretmanager.secretAccessor"
    )

    for role in "${roles[@]}"; do
        gcloud projects add-iam-policy-binding "$PROJECT_ID" \
            --member="serviceAccount:$SA_EMAIL" \
            --role="$role" \
            --quiet 2>/dev/null
        log_success "Granted $role"
    done

    # Create and download key
    local key_file="$TEMP_DIR/gcp-key.json"
    log_info "Creating key for service account..."

    gcloud iam service-accounts keys create "$key_file" \
        --iam-account="$SA_EMAIL" 2>/dev/null
    log_success "Service account key created"

    # Set as GitHub secret
    gh secret set GCP_SERVICE_ACCOUNT_KEY -R "$GITHUB_REPO" < "$key_file"
    log_success "GCP_SERVICE_ACCOUNT_KEY set successfully"
}

provide_existing_key_file() {
    prompt_user "Enter path to GCP service account key file: " KEY_FILE false

    if [ -f "$KEY_FILE" ]; then
        gh secret set GCP_SERVICE_ACCOUNT_KEY -R "$GITHUB_REPO" < "$KEY_FILE"
        log_success "GCP_SERVICE_ACCOUNT_KEY set successfully"
    else
        log_error "File not found: $KEY_FILE"
    fi
}

################################################################################
# Kubernetes Config
################################################################################

setup_kubeconfig() {
    log_section "☸️  KUBERNETES CONFIG"

    log_info "Kubeconfig is required to deploy to your Kubernetes cluster"
    echo ""

    # Check if secret already exists
    local kubeconfig_exists=$(gh secret list -R "$GITHUB_REPO" 2>/dev/null | grep -c "KUBECONFIG" || true)

    if [ "$kubeconfig_exists" -gt 0 ]; then
        log_warning "KUBECONFIG already exists in GitHub secrets"
        if ! confirm_action "Do you want to update it?"; then
            log_info "Skipping KUBECONFIG"
            return
        fi
    fi

    echo "Choose an option:"
    echo "  1) Use current kubectl context"
    echo "  2) Use kubeconfig from cluster setup script"
    echo "  3) Provide kubeconfig file path"
    echo "  4) Skip (will set up later)"
    echo ""
    prompt_user "Enter choice [1-4]: " choice false

    case $choice in
        1)
            use_current_kubectl_context
            ;;
        2)
            use_cluster_setup_kubeconfig
            ;;
        3)
            provide_kubeconfig_file
            ;;
        4)
            log_info "Skipping Kubeconfig"
            log_warning "Remember to set KUBECONFIG secret before deploying to Kubernetes"
            return
            ;;
        *)
            log_error "Invalid choice"
            return
            ;;
    esac
}

use_current_kubectl_context() {
    log_info "Using current kubectl context..."

    if [ ! -f ~/.kube/config ]; then
        log_error "No kubeconfig found at ~/.kube/config"
        return
    fi

    # Show current context
    local current_context=$(kubectl config current-context 2>/dev/null || echo "none")
    log_info "Current context: $current_context"

    if ! confirm_action "Use this context?"; then
        log_info "Skipping"
        return
    fi

    # Base64 encode and set secret
    cat ~/.kube/config | base64 | gh secret set KUBECONFIG -R "$GITHUB_REPO"
    log_success "KUBECONFIG set successfully"
}

use_cluster_setup_kubeconfig() {
    local kubeconfig_path="$HOME/.kube/config-videotube-k8s"

    if [ -f "$kubeconfig_path" ]; then
        log_info "Found kubeconfig from cluster setup script"
        cat "$kubeconfig_path" | base64 | gh secret set KUBECONFIG -R "$GITHUB_REPO"
        log_success "KUBECONFIG set successfully"
    else
        log_error "Kubeconfig not found at: $kubeconfig_path"
        log_info "Run the cluster setup script first: ./deployment/setup-k8s-cluster.sh"
    fi
}

provide_kubeconfig_file() {
    prompt_user "Enter path to kubeconfig file: " KUBECONFIG_FILE false

    if [ -f "$KUBECONFIG_FILE" ]; then
        cat "$KUBECONFIG_FILE" | base64 | gh secret set KUBECONFIG -R "$GITHUB_REPO"
        log_success "KUBECONFIG set successfully"
    else
        log_error "File not found: $KUBECONFIG_FILE"
    fi
}

################################################################################
# Summary
################################################################################

show_summary() {
    log_section "📋 SUMMARY"

    log_info "Fetching current GitHub secrets..."
    echo ""

    gh secret list -R "$GITHUB_REPO" | while read line; do
        echo "  ✓ $line"
    done

    echo ""
    log_success "GitHub secrets setup complete!"
    echo ""
    echo "Next steps:"
    echo "  1. Verify secrets at: https://github.com/$GITHUB_REPO/settings/secrets/actions"
    echo "  2. Push to main/production branch to trigger deployment"
    echo "  3. Monitor deployment at: https://github.com/$GITHUB_REPO/actions"
    echo ""
}

################################################################################
# Main Menu
################################################################################

show_main_menu() {
    log_section "🚀 VIDEOTUBE SECRETS SETUP"

    echo "This script will help you set up GitHub secrets for:"
    echo "  • Docker Hub credentials (image registry)"
    echo "  • GCP Service Account (cloud services)"
    echo "  • Kubernetes config (cluster deployment)"
    echo ""

    if ! confirm_action "Continue with setup?"; then
        log_info "Setup cancelled"
        exit 0
    fi
}

################################################################################
# Main Execution
################################################################################

main() {
    # Setup cleanup trap
    trap cleanup_temp_dir EXIT

    create_temp_dir
    show_main_menu
    preflight_checks
    select_github_repo

    setup_docker_credentials
    setup_gcp_credentials
    setup_kubeconfig

    show_summary
}

# Run main function
main "$@"

