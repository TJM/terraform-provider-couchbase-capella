package datasources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/api"
	"github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/errors"
	providerschema "github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/schema"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &DataApi{}
	_ datasource.DataSourceWithConfigure = &DataApi{}
)

// DataApi is the data source implementation.
type DataApi struct {
	*providerschema.Data
}

// NewDataApi is a helper function to simplify the provider implementation.
func NewDataApi() datasource.DataSource {
	return &DataApi{}
}

// Metadata returns the data source type name.
func (d *DataApi) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_data_api"
}

// Schema defines schema for Data API resource.
func (d *DataApi) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataApiSchema()
}

// Read refreshes the Terraform state with the latest data of the Data API.
func (d *DataApi) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state providerschema.DataApi
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := d.validate(state)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error validating Capella Data API",
			"Could not validate Data API in cluster "+state.ClusterId.String()+": "+err.Error(),
		)
		return
	}

	var (
		organizationId = state.OrganizationId.ValueString()
		projectId      = state.ProjectId.ValueString()
		clusterId      = state.ClusterId.ValueString()
	)

	url := fmt.Sprintf("%s/v4/organizations/%s/projects/%s/clusters/%s/dataAPI", d.HostURL, organizationId, projectId, clusterId)
	cfg := api.EndpointCfg{Url: url, Method: http.MethodGet, SuccessStatus: http.StatusOK}
	response, err := d.ClientV1.ExecuteWithRetry(
		ctx,
		cfg,
		nil,
		d.Token,
		nil,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Capella Data API",
			"Could not read Data API in cluster "+state.ClusterId.String()+": "+api.ParseError(err),
		)
		return
	}

	dataApiStatus := api.GetDataApiStatusResponse{}
	err = json.Unmarshal(response.Body, &dataApiStatus)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error unmarshalling Data API status",
			"Could not unmarshall Data API status, unexpected error: "+err.Error(),
		)
		return
	}

	state.Enabled = types.BoolValue(dataApiStatus.Enabled)
	state.EnabledForNetworkPeering = types.BoolValue(dataApiStatus.EnabledForNetworkPeering)
	state.State = types.StringValue(dataApiStatus.State)
	state.StateForNetworkPeering = types.StringValue(dataApiStatus.StateForNetworkPeering)
	state.ConnectionString = types.StringValue(dataApiStatus.ConnectionString)

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Configure adds the provider configured client to the Data API data source.
func (d *DataApi) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	data, ok := req.ProviderData.(*providerschema.Data)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *providerschema.Data, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.Data = data
}

// validate ensures organization id, project id and cluster id are valued.
func (d *DataApi) validate(state providerschema.DataApi) error {
	if state.OrganizationId.IsNull() {
		return errors.ErrOrganizationIdMissing
	}
	if state.ProjectId.IsNull() {
		return errors.ErrProjectIdMissing
	}
	if state.ClusterId.IsNull() {
		return errors.ErrClusterIdMissing
	}
	return nil
}
