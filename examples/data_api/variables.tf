variable "auth_token" {
  description = "Authentication API Key"
  sensitive   = true
}

variable "organization_id" {
  description = "Capella Organization ID"
}

variable "project_id" {
  description = "Capella Project ID"
}

variable "cluster_id" {
  description = "Capella Cluster ID"
}

variable "enabled" {
  description = "Enable or disable Data API"
  default     = true
}

variable "enabled_for_network_peering" {
  description = "Enable or disable network peering for Data API"
  default     = false
}
