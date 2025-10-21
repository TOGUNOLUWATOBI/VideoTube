output "instance_name" {
  description = "Name of the compute instance"
  value       = google_compute_instance.app_server.name
}

output "instance_external_ip" {
  description = "External IP address of the compute instance"
  value       = google_compute_instance.app_server.network_interface[0].access_config[0].nat_ip
}

output "instance_internal_ip" {
  description = "Internal IP address of the compute instance"
  value       = google_compute_instance.app_server.network_interface[0].network_ip
}

output "ssh_command" {
  description = "SSH command to connect to the instance"
  value       = "gcloud compute ssh ${google_compute_instance.app_server.name} --zone=${var.zone} --project=${var.project_id}"
}

output "service_account_email" {
  description = "Email of the service account"
  value       = google_service_account.app_server.email
}

output "vpc_name" {
  description = "Name of the VPC"
  value       = google_compute_network.vpc.name
}

output "subnet_name" {
  description = "Name of the subnet"
  value       = google_compute_subnetwork.subnet.name
}

