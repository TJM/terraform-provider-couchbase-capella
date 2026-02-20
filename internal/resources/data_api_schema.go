package resources

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"

	custommodifier "github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/resources/custom_plan_modifiers"
)

func DataApiSchema() schema.Schema {
	attrs := make(map[string]schema.Attribute)

	// Required path parameters with RequiresReplace
	attrs["organization_id"] = schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "The GUID4 ID of the organization.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["project_id"] = schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "The GUID4 ID of the project.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}
	attrs["cluster_id"] = schema.StringAttribute{
		Required:            true,
		MarkdownDescription: "The GUID4 ID of the cluster.",
		PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
	}

	// Enabled field with custom plan modifier to block creation when false
	attrs["enabled"] = schema.BoolAttribute{
		Required:            true,
		MarkdownDescription: "Indicates whether Data API is enabled or disabled on the cluster.",
		PlanModifiers:       []planmodifier.Bool{custommodifier.BlockCreateWhenEnabledSetToFalse()},
	}

	// Optional network peering field with default false
	attrs["enabled_for_network_peering"] = schema.BoolAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Whether network peering is enabled for the Data API. When enabled, Data API can be accessed over private network connections.",
		Default:             booldefault.StaticBool(false),
	}

	// Computed fields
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
		MarkdownDescription: "This resource allows you to manage the Data API configuration for an operational cluster. The Data API must be enabled to allow applications to access cluster data via HTTP endpoints. You can optionally enable network peering to allow Data API access over private network connections.",
		Attributes:          attrs,
	}
}
