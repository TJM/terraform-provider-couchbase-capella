package schema

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/errors"
)

// DataApi represents the Data API configuration for a cluster.
type DataApi struct {
	// OrganizationId is the ID of the organization to which the Capella cluster belongs.
	OrganizationId types.String `tfsdk:"organization_id"`

	// ProjectId is the ID of the project to which the Capella cluster belongs.
	ProjectId types.String `tfsdk:"project_id"`

	// ClusterId is the ID of the cluster.
	ClusterId types.String `tfsdk:"cluster_id"`

	// Enabled indicates if Data API is enabled/disabled on cluster.
	Enabled types.Bool `tfsdk:"enabled"`

	// EnabledForNetworkPeering indicates if network peering is enabled for Data API.
	EnabledForNetworkPeering types.Bool `tfsdk:"enabled_for_network_peering"`

	// State is the current state of the Data API (enabled, enabling, disabled, disabling, configuring).
	State types.String `tfsdk:"state"`

	// StateForNetworkPeering is the current state of network peering (enabled, enabling, disabled, disabling).
	StateForNetworkPeering types.String `tfsdk:"state_for_network_peering"`

	// ConnectionString is the Data API connection string.
	ConnectionString types.String `tfsdk:"connection_string"`
}

// Validate is used to verify that IDs have been properly imported.
func (d *DataApi) Validate() (map[Attr]string, error) {
	state := map[Attr]basetypes.StringValue{
		OrganizationId: d.OrganizationId,
		ProjectId:      d.ProjectId,
		ClusterId:      d.ClusterId,
	}

	IDs, err := validateSchemaState(state, ClusterId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", errors.ErrValidatingResource, err)
	}

	return IDs, nil
}
