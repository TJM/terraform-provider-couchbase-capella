# Capella Data API Example

This example shows how to enable/disable Data API in Capella.

To run, configure your Couchbase Capella provider as described in README in the root of this project.

# Example Walkthrough

In this example, we are going to do the following.

1. CREATE: Enable Data API on the cluster as shown in `enable_data_api.tf` file.
2. UPDATE: Toggle network peering for Data API.
3. LIST: Get Data API status as shown in the `get_status.tf` file.
4. DELETE: Disable Data API on the cluster.
5. IMPORT: Import Data API status into the state file.

If you check the `terraform.template.tfvars` file - you can see that we need the main variables to run the terraform commands.
Make sure you copy the file to `terraform.tfvars` and update the values of the variables as per the correct organization access.

## CREATE

Command: `terraform apply`

Sample Output:
```
terraform apply

Terraform used the selected providers to generate the following execution plan. Resource actions are indicated with the
following symbols:
  + create

Terraform will perform the following actions:

  # couchbase-capella_data_api.example will be created
  + resource "couchbase-capella_data_api" "example" {
      + cluster_id                  = "ffffffff-aaaa-1414-eeee-000000000000"
      + connection_string           = (sensitive value)
      + enabled                     = true
      + enabled_for_network_peering = false
      + organization_id             = "ffffffff-aaaa-1414-eeee-000000000000"
      + project_id                  = "ffffffff-aaaa-1414-eeee-000000000000"
      + state                       = (known after apply)
      + state_for_network_peering   = (known after apply)
    }

Plan: 1 to add, 0 to change, 0 to destroy.

Changes to Outputs:
  + data_api_connection_string = (sensitive value)
  + data_api_state             = (known after apply)

Do you want to perform these actions?
  Terraform will perform the actions described above.
  Only 'yes' will be accepted to approve.

  Enter a value: yes

couchbase-capella_data_api.example: Creating...
couchbase-capella_data_api.example: Still creating... [10s elapsed]
couchbase-capella_data_api.example: Still creating... [20s elapsed]
couchbase-capella_data_api.example: Creation complete after 2m15s

Apply complete! Resources: 1 added, 0 changed, 0 destroyed.

Outputs:

data_api_connection_string = <sensitive>
data_api_state = "enabled"
```

Note the outputs. It displays the Data API state and connection string (sensitive).

## UPDATE

Let's enable network peering for the Data API.

Command: Update `enabled_for_network_peering` to `true` in `terraform.tfvars` and run `terraform apply`

Sample Output:
```
terraform apply

Terraform used the selected providers to generate the following execution plan. Resource actions are indicated with the
following symbols:
  ~ update in-place

Terraform will perform the following actions:

  # couchbase-capella_data_api.example will be updated in-place
  ~ resource "couchbase-capella_data_api" "example" {
      ~ enabled_for_network_peering = false -> true
        # (6 unchanged attributes hidden)
    }

Plan: 0 to add, 1 to change, 0 to destroy.

Do you want to perform these actions?
  Terraform will perform the actions described above.
  Only 'yes' will be accepted to approve.

  Enter a value: yes

couchbase-capella_data_api.example: Modifying...
couchbase-capella_data_api.example: Still modifying... [10s elapsed]
couchbase-capella_data_api.example: Still modifying... [20s elapsed]
couchbase-capella_data_api.example: Modifications complete after 1m45s

Apply complete! Resources: 0 added, 1 changed, 0 destroyed.
```

## LIST

Command: `terraform plan` or `terraform apply`

The `get_status.tf` file will output the current Data API status.

Sample Output:
```
data_api_status = {
  "cluster_id" = "ffffffff-aaaa-1414-eeee-000000000000"
  "connection_string" = "<sensitive>"
  "enabled" = true
  "enabled_for_network_peering" = true
  "organization_id" = "ffffffff-aaaa-1414-eeee-000000000000"
  "project_id" = "ffffffff-aaaa-1414-eeee-000000000000"
  "state" = "enabled"
  "state_for_network_peering" = "enabled"
}
```

## DELETE

Command: `terraform destroy`

Sample Output:
```
terraform destroy

Terraform used the selected providers to generate the following execution plan. Resource actions are indicated with the
following symbols:
  - destroy

Terraform will perform the following actions:

  # couchbase-capella_data_api.example will be destroyed
  - resource "couchbase-capella_data_api" "example" {
      - cluster_id                  = "ffffffff-aaaa-1414-eeee-000000000000" -> null
      - connection_string           = (sensitive value) -> null
      - enabled                     = true -> null
      - enabled_for_network_peering = true -> null
      - organization_id             = "ffffffff-aaaa-1414-eeee-000000000000" -> null
      - project_id                  = "ffffffff-aaaa-1414-eeee-000000000000" -> null
      - state                       = "enabled" -> null
      - state_for_network_peering   = "enabled" -> null
    }

Plan: 0 to add, 0 to change, 1 to destroy.

Do you really want to destroy all resources?
  Terraform will perform the actions described above.
  Only 'yes' will be accepted to approve.

  Enter a value: yes

couchbase-capella_data_api.example: Destroying...
couchbase-capella_data_api.example: Still destroying... [10s elapsed]
couchbase-capella_data_api.example: Still destroying... [20s elapsed]
couchbase-capella_data_api.example: Destruction complete after 1m30s

Destroy complete! Resources: 1 destroyed.
```

## IMPORT

Command: `terraform import couchbase-capella_data_api.example <cluster_id>`

Sample Output:
```
terraform import couchbase-capella_data_api.example ffffffff-aaaa-1414-eeee-000000000000

couchbase-capella_data_api.example: Importing from ID "ffffffff-aaaa-1414-eeee-000000000000"...
couchbase-capella_data_api.example: Import prepared!
  Prepared couchbase-capella_data_api for import
couchbase-capella_data_api.example: Refreshing state...

Import successful!

The resources that were imported are shown above. These resources are now in
your Terraform state and will henceforth be managed by Terraform.
```
