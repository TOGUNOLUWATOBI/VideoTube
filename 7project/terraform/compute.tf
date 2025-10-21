# Service Account for the compute instance
resource "google_service_account" "app_server" {
  account_id   = "${var.environment}-app-server"
  display_name = "Application Server Service Account"
  description  = "Service account for the application server"
}

# IAM bindings for Secret Manager
resource "google_project_iam_member" "secret_accessor" {
  project = var.project_id
  role    = "roles/secretmanager.secretAccessor"
  member  = "serviceAccount:${google_service_account.app_server.email}"
}

# IAM bindings for Storage (if needed for video uploads)
resource "google_project_iam_member" "storage_admin" {
  project = var.project_id
  role    = "roles/storage.admin"
  member  = "serviceAccount:${google_service_account.app_server.email}"
}

# IAM bindings for Transcoder (if needed)
resource "google_project_iam_member" "transcoder_admin" {
  project = var.project_id
  role    = "roles/transcoder.admin"
  member  = "serviceAccount:${google_service_account.app_server.email}"
}

# Compute Instance
resource "google_compute_instance" "app_server" {
  name         = "${var.environment}-app-server"
  machine_type = var.machine_type
  zone         = var.zone

  tags = ["app-server"]

  boot_disk {
    initialize_params {
      image = "ubuntu-os-cloud/ubuntu-2204-lts"
      size  = var.disk_size_gb
      type  = "pd-standard"
    }
  }

  network_interface {
    subnetwork = google_compute_subnetwork.subnet.id

    # Assign external IP
    access_config {
      // Ephemeral public IP
    }
  }

  service_account {
    email  = google_service_account.app_server.email
    scopes = ["cloud-platform"]
  }

  metadata = {
    enable-oslogin = "TRUE"
  }

  metadata_startup_script = file("${path.module}/scripts/startup.sh")

  allow_stopping_for_update = true

  labels = {
    environment = var.environment
    managed_by  = "terraform"
  }
}

