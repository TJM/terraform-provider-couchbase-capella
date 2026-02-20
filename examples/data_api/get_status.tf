output "data_api_status" {
  value = data.couchbase-capella_data_api.status
}

data "couchbase-capella_data_api" "status" {
  organization_id = var.organization_id
  project_id      = var.project_id
  cluster_id      = var.cluster_id
}
