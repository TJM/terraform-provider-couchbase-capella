resource "couchbase-capella_data_api" "example" {
  organization_id             = var.organization_id
  project_id                  = var.project_id
  cluster_id                  = var.cluster_id
  enabled                     = var.enabled
  enabled_for_network_peering = var.enabled_for_network_peering
}

output "data_api_state" {
  value = couchbase-capella_data_api.example.state
}

output "data_api_connection_string" {
  value     = couchbase-capella_data_api.example.connection_string
  sensitive = true
}
