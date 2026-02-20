package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/api"
	"github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/errors"
	providerschema "github.com/couchbasecloud/terraform-provider-couchbase-capella/internal/schema"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &DataApi{}
	_ resource.ResourceWithConfigure   = &DataApi{}
	_ resource.ResourceWithImportState = &DataApi{}
)

const (
	errorMessageWhileEnablingDataApi = "There is an error while enabling Data API. Please check in Capella to see if there are any hanging resources that have been created, unexpected error: "
)

// DataApi is the Data API resource implementation.
type DataApi struct {
	*providerschema.Data
}

// NewDataApi is a helper function to simplify the provider implementation.
func NewDataApi() resource.Resource {
	return &DataApi{}
}

// Metadata returns the Data API resource type name.
func (d *DataApi) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_data_api"
}

// Schema defines the schema for the Data API resource.
func (d *DataApi) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = DataApiSchema()
}

// Create enables Data API.
func (d *DataApi) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan providerschema.DataApi
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := validateCreateDataApi(plan)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error validating Data API request",
			"Could not validate Data API request, unexpected error: "+err.Error(),
		)
		return
	}

	var (
		organizationId = plan.OrganizationId.ValueString()
		projectId      = plan.ProjectId.ValueString()
		clusterId      = plan.ClusterId.ValueString()
	)

	// Build request body
	requestBody := api.UpdateDataApiRequest{
		EnableDataApi:        plan.Enabled.ValueBool(),
		EnableNetworkPeering: plan.EnabledForNetworkPeering.ValueBool(),
	}

	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error marshaling Data API request",
			"Could not marshal Data API request, unexpected error: "+err.Error(),
		)
		return
	}

	url := fmt.Sprintf(
		"%s/v4/organizations/%s/projects/%s/clusters/%s/dataAPI",
		d.HostURL,
		organizationId,
		projectId,
		clusterId,
	)

	cfg := api.EndpointCfg{Url: url, Method: http.MethodPut, SuccessStatus: http.StatusAccepted}
	_, err = d.ClientV1.ExecuteWithRetry(
		ctx,
		cfg,
		requestBodyBytes,
		d.Token,
		nil,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error enabling Data API",
			errorMessageWhileEnablingDataApi+api.ParseError(err),
		)
		return
	}

	diags = resp.State.Set(ctx, initializeDataApiPlan(plan))
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err = d.waitUntilStatusChanges(ctx, true, plan.EnabledForNetworkPeering.ValueBool(), organizationId, projectId, clusterId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error could not enable Data API",
			"Error could not enable Data API, unexpected error: "+err.Error(),
		)
	}

	refreshedState, err := d.getServiceState(ctx, organizationId, projectId, clusterId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading Data API status",
			"Error reading Data API status, unexpected error: "+err.Error(),
		)

		return
	}

	diags = resp.State.Set(ctx, refreshedState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read reads the Data API status.
func (d *DataApi) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state providerschema.DataApi
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	IDs, err := state.Validate()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Data API in Capella",
			"Could not read Capella Data API on cluster "+state.ClusterId.String()+": "+err.Error(),
		)
		return
	}

	var (
		organizationId = IDs[providerschema.OrganizationId]
		projectId      = IDs[providerschema.ProjectId]
		clusterId      = IDs[providerschema.ClusterId]
	)

	refreshedState, err := d.getServiceState(ctx, organizationId, projectId, clusterId)
	if err != nil {
		resourceNotFound, errString := api.CheckResourceNotFoundError(err)
		if resourceNotFound {
			tflog.Info(ctx, "resource doesn't exist in remote server removing resource from state file")
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Error reading Data API status",
			"Error reading Data API status, unexpected error: "+errString,
		)

		return
	}

	diags = resp.State.Set(ctx, &refreshedState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Update will enable/disable the Data API.
func (d *DataApi) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var config providerschema.DataApi
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build request body
	requestBody := api.UpdateDataApiRequest{
		EnableDataApi:        config.Enabled.ValueBool(),
		EnableNetworkPeering: config.EnabledForNetworkPeering.ValueBool(),
	}

	// If disabling Data API, always set network peering to false
	if !config.Enabled.ValueBool() {
		requestBody.EnableNetworkPeering = false
	}

	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error marshaling Data API request",
			"Could not marshal Data API request, unexpected error: "+err.Error(),
		)
		return
	}

	url := fmt.Sprintf(
		"%s/v4/organizations/%s/projects/%s/clusters/%s/dataAPI",
		d.HostURL,
		config.OrganizationId.ValueString(),
		config.ProjectId.ValueString(),
		config.ClusterId.ValueString(),
	)

	cfg := api.EndpointCfg{Url: url, Method: http.MethodPut, SuccessStatus: http.StatusAccepted}
	status := "enabling"

	if !config.Enabled.ValueBool() {
		status = "disabling"
	}

	_, err = d.ClientV1.ExecuteWithRetry(
		ctx,
		cfg,
		requestBodyBytes,
		d.Token,
		nil,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error "+status+" Data API",
			"Error "+status+" Data API, unexpected error: "+err.Error(),
		)
		return
	}

	err = d.waitUntilStatusChanges(ctx,
		config.Enabled.ValueBool(),
		config.EnabledForNetworkPeering.ValueBool(),
		config.OrganizationId.ValueString(),
		config.ProjectId.ValueString(),
		config.ClusterId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error "+status+" Data API",
			"Error "+status+" Data API, unexpected error: "+err.Error(),
		)
		return
	}

	refreshedState, err := d.getServiceState(ctx,
		config.OrganizationId.ValueString(),
		config.ProjectId.ValueString(),
		config.ClusterId.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error reading Data API status",
			"Error reading Data API status, unexpected error: "+err.Error(),
		)

		return
	}

	diags = resp.State.Set(ctx, refreshedState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Delete disables Data API on the cluster.
func (d *DataApi) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state providerschema.DataApi
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	IDs, err := state.Validate()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error validating Data API in Capella",
			"Could not validate Capella Data API on cluster "+state.ClusterId.String()+": "+err.Error(),
		)
		return
	}

	var (
		organizationId = IDs[providerschema.OrganizationId]
		projectId      = IDs[providerschema.ProjectId]
		clusterId      = IDs[providerschema.ClusterId]
	)

	// If Data API is already disabled, just remove the resource from the state file.
	if !state.Enabled.ValueBool() {
		return
	}

	// Build request body to disable Data API and network peering
	requestBody := api.UpdateDataApiRequest{
		EnableDataApi:        false,
		EnableNetworkPeering: false,
	}

	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error marshaling Data API request",
			"Could not marshal Data API request, unexpected error: "+err.Error(),
		)
		return
	}

	url := fmt.Sprintf(
		"%s/v4/organizations/%s/projects/%s/clusters/%s/dataAPI",
		d.HostURL,
		organizationId,
		projectId,
		clusterId,
	)

	cfg := api.EndpointCfg{Url: url, Method: http.MethodPut, SuccessStatus: http.StatusAccepted}
	_, err = d.ClientV1.ExecuteWithRetry(
		ctx,
		cfg,
		requestBodyBytes,
		d.Token,
		nil,
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error disabling Data API",
			"Could not disable Data API for cluster "+clusterId+" unexpected error: "+err.Error(),
		)
		return
	}

	err = d.waitUntilStatusChanges(ctx, false, false, organizationId, projectId, clusterId)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error could not disable Data API",
			"Error could not disable Data API, unexpected error: "+err.Error(),
		)
	}
}

// Configure adds the provider configured api to the Data API resource.
func (d *DataApi) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	data, ok := req.ProviderData.(*providerschema.Data)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *providerschema.Data, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	d.Data = data
}

// ImportState imports a Data API status.
func (d *DataApi) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("cluster_id"), req, resp)
}

// validateCreateDataApi ensures organization id, project id and cluster id are valued.
func validateCreateDataApi(plan providerschema.DataApi) error {
	if plan.OrganizationId.IsNull() {
		return errors.ErrOrganizationIdCannotBeEmpty
	}
	if plan.ProjectId.IsNull() {
		return errors.ErrProjectIdMissing
	}
	if plan.ClusterId.IsNull() {
		return errors.ErrClusterIdMissing
	}

	return nil
}

// initializeDataApiPlan initializes an instance of providerschema.DataApi
// with the specified plan. It marks all computed fields as null.
func initializeDataApiPlan(plan providerschema.DataApi) providerschema.DataApi {
	if plan.Enabled.IsNull() || plan.Enabled.IsUnknown() {
		plan.Enabled = types.BoolNull()
	}
	if plan.EnabledForNetworkPeering.IsNull() || plan.EnabledForNetworkPeering.IsUnknown() {
		plan.EnabledForNetworkPeering = types.BoolValue(false)
	}
	plan.State = types.StringNull()
	plan.StateForNetworkPeering = types.StringNull()
	plan.ConnectionString = types.StringNull()
	return plan
}

// waitUntilStatusChanges waits until the service status changes on the cluster.
func (d *DataApi) waitUntilStatusChanges(ctx context.Context, targetEnabled bool, targetPeeringEnabled bool, organizationId, projectId, clusterId string) error {
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, time.Minute*60)
	defer cancel()

	timer := time.NewTimer(time.Minute * 1)

	for {
		select {
		case <-ctx.Done():
			return errors.ErrDataApiTimeout

		case <-timer.C:
			response, err := d.getServiceStatus(ctx, organizationId, projectId, clusterId)
			if err != nil {
				return err
			}

			// Check if Data API has reached target state
			if response.Enabled == targetEnabled {
				// If disabling, we're done when enabled=false
				if !targetEnabled && response.State == "disabled" {
					return nil
				}

				// If enabling, check state is "enabled" not "enabling"
				if targetEnabled && response.State == "enabled" {
					// Also check peering state matches if peering is enabled
					if !targetPeeringEnabled || response.EnabledForNetworkPeering == targetPeeringEnabled {
						return nil
					}
				}
			}

			timer.Reset(time.Minute * 1)
		}
	}
}

// getServiceStatus retrieves current Data API status.
func (d *DataApi) getServiceStatus(ctx context.Context, organizationId, projectId, clusterId string) (*api.GetDataApiStatusResponse, error) {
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
		return nil, err
	}

	status := api.GetDataApiStatusResponse{}
	err = json.Unmarshal(response.Body, &status)
	if err != nil {
		return nil, err
	}

	return &status, nil
}

// getServiceState morphs service status into a terraform schema.
func (d *DataApi) getServiceState(ctx context.Context, organizationId, projectId, clusterId string) (*providerschema.DataApi, error) {
	response, err := d.getServiceStatus(ctx, organizationId, projectId, clusterId)
	if err != nil {
		return nil, err
	}

	state := providerschema.DataApi{
		OrganizationId:           types.StringValue(organizationId),
		ProjectId:                types.StringValue(projectId),
		ClusterId:                types.StringValue(clusterId),
		Enabled:                  types.BoolValue(response.Enabled),
		EnabledForNetworkPeering: types.BoolValue(response.EnabledForNetworkPeering),
		State:                    types.StringValue(response.State),
		StateForNetworkPeering:   types.StringValue(response.StateForNetworkPeering),
		ConnectionString:         types.StringValue(response.ConnectionString),
	}

	return &state, nil
}
