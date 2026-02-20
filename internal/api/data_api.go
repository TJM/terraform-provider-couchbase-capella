package api

// GetDataApiStatusResponse is the response received from the Capella V4 Public API
// when getting Data API status.
type GetDataApiStatusResponse struct {
	// Enabled indicates whether Data API is enabled or disabled on the cluster.
	Enabled bool `json:"enabled"`

	// EnabledForNetworkPeering indicates whether network peering is enabled for the Data API.
	EnabledForNetworkPeering bool `json:"enabledForNetworkPeering"`

	// State is the current status of the Data API.
	// Values: enabled, enabling, disabled, disabling, configuring
	State string `json:"state"`

	// StateForNetworkPeering is the current status for network peering.
	// Values: enabled, enabling, disabled, disabling
	StateForNetworkPeering string `json:"stateForNetworkPeering"`

	// ConnectionString is the connection string for the Data API service.
	ConnectionString string `json:"connectionString"`
}

// UpdateDataApiRequest is the request body for updating Data API configuration.
type UpdateDataApiRequest struct {
	// EnableDataApi enables or disables Data API for the cluster.
	EnableDataApi bool `json:"enableDataApi"`

	// EnableNetworkPeering enables or disables network peering when Data API is enabled.
	EnableNetworkPeering bool `json:"enableNetworkPeering"`
}
