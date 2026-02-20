package datasources

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

// DataApiSchema returns the schema for the DataApi data source.
func DataApiSchema() schema.Schema {
	attrs := make(map[string]schema.Attribute)

	// Required input fields
	attrs["organization_id"] = schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "The GUID4 ID of the organization.",
	}
	attrs["project_id"] = schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "The GUID4 ID of the project.",
	}
	attrs["cluster_id"] = schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "The GUID4 ID of the cluster.",
	}

	// Computed output fields
	attrs["enabled"] = schema.BoolAttribute{
		Computed:            true,
		MarkdownDescription: "Indicates whether Data API is enabled or disabled on the cluster.",
	}
	attrs["enabled_for_network_peering"] = schema.BoolAttribute{
		Computed:            true,
		MarkdownDescription: "Whether network peering is enabled for the Data API.",
	}
	attrs["state"] = schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "Current status of the Data API. Possible values: `enabled`, `enabling`, `disabled`, `disabling`, `configuring`.",
	}
	attrs["state_for_network_peering"] = schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "Current status for network peering. Possible values: `enabled`, `enabling`, `disabled`, `disabling`.",
	}
	attrs["connection_string"] = schema.StringAttribute{
		Computed:            true,
		Sensitive:           true,
		MarkdownDescription: "The connection string for the Data API service.",
	}

	return schema.Schema{
		MarkdownDescription: "The data source to retrieve Data API configuration and status for a cluster.",
		Attributes:          attrs,
	}
}
