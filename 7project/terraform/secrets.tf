# Secret Manager secrets for your application

# JWT Secret
resource "google_secret_manager_secret" "jwt_secret" {
  secret_id = "${var.environment}-jwt-secret"

  replication {
    auto {}
  }

  labels = {
    environment = var.environment
    service     = "auth"
  }
}

# Database password (for containerized DB)
resource "google_secret_manager_secret" "db_password" {
  secret_id = "${var.environment}-db-password"

  replication {
    auto {}
  }

  labels = {
    environment = var.environment
    service     = "database"
  }
}

# SMTP Password (for email service)
resource "google_secret_manager_secret" "smtp_password" {
  secret_id = "${var.environment}-smtp-password"

  replication {
    auto {}
  }

  labels = {
    environment = var.environment
    service     = "email"
  }
}

# Google OAuth Client Secret
resource "google_secret_manager_secret" "google_oauth_secret" {
  secret_id = "${var.environment}-google-oauth-client-secret"

  replication {
    auto {}
  }

  labels = {
    environment = var.environment
    service     = "auth"
  }
}

# Note: You need to manually add the secret values using:
# gcloud secrets versions add <secret-id> --data-file=<path-to-file>
# or
# echo -n "your-secret-value" | gcloud secrets versions add <secret-id> --data-file=-

