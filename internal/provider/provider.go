// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	snapcd "terraform-provider-snapcd/client"
	"terraform-provider-snapcd/internal/provider/agent"
	"terraform-provider-snapcd/internal/provider/engine_flags"
	"terraform-provider-snapcd/internal/provider/extra_files"
	"terraform-provider-snapcd/internal/provider/hooks"
	"terraform-provider-snapcd/internal/provider/identity"
	"terraform-provider-snapcd/internal/provider/integration"
	"terraform-provider-snapcd/internal/provider/integration_events"
	"terraform-provider-snapcd/internal/provider/missions"
	"terraform-provider-snapcd/internal/provider/module"
	"terraform-provider-snapcd/internal/provider/module_input"
	"terraform-provider-snapcd/internal/provider/namespace"
	"terraform-provider-snapcd/internal/provider/namespace_input"
	"terraform-provider-snapcd/internal/provider/output"
	"terraform-provider-snapcd/internal/provider/policies"
	"terraform-provider-snapcd/internal/provider/role_assignments"
	"terraform-provider-snapcd/internal/provider/runner"
	"terraform-provider-snapcd/internal/provider/secret"
	"terraform-provider-snapcd/internal/provider/stack"
	"terraform-provider-snapcd/internal/provider/state_store"
	"terraform-provider-snapcd/internal/provider/trigger_paths"
	"terraform-provider-snapcd/utils"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &snapcdProvider{}
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &snapcdProvider{
			version: version,
		}
	}
}

// snapcdProvider is the provider implementation.
type snapcdProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// snapcdProviderModel maps provider schema data to a Go type.
type snapcdProviderModel struct {
	Url                                 types.String `tfsdk:"url"`
	OrganizationId                      types.String `tfsdk:"organization_id"`
	InsecureSkipVerify                  types.Bool   `tfsdk:"insecure_skip_verify"`
	HealthCheckIntervalSeconds          types.Int64  `tfsdk:"health_check_interval_seconds"`
	HealthCheckTimeoutSeconds           types.Int64  `tfsdk:"health_check_timeout_seconds"`
	AccessToken                         types.String `tfsdk:"access_token"`
	ClientId                            types.String `tfsdk:"client_id"`
	ClientSecret                        types.String `tfsdk:"client_secret"`
	FederatedTokenFile                  types.String `tfsdk:"federated_token_file"`
	HoldModules                         types.Bool   `tfsdk:"hold_modules"`
	HoldModulesHeartbeatIntervalSeconds types.Int64  `tfsdk:"hold_modules_heartbeat_interval_seconds"`
	HoldModulesHeartbeatBufferSeconds   types.Int64  `tfsdk:"hold_modules_heartbeat_buffer_seconds"`
}

// Metadata returns the provider type name.
func (p *snapcdProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "snapcd"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *snapcdProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with snapcd.\n\nThe provider authenticates with the first of these that is set, in the configuration or the environment: `access_token`; `client_id` with `client_secret`; `client_id` with `federated_token_file`. When none is set, it asks the snapcd CLI for the signed-in user's token, as the azurerm provider asks the Azure CLI. Run `snapcd login` first. The Server URL, the organization and `insecure_skip_verify` then also come from the CLI context, unless they are set. `SNAPCD_CLI_CONTEXT` picks a context other than the current one, and `SNAPCD_CLI_PATH` names the CLI binary when it is not `snapcd` on the PATH.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				Description: "URL where the Snapcd API is served. Defaults to https://snapcd.io. Can also be set via the SNAPCD_URL environment variable.",
				Optional:    true,
			},
			"organization_id": schema.StringAttribute{
				Description: "Organization ID for the SnapCd API. Can also be set via the SNAPCD_ORGANIZATION_ID environment variable.",
				Optional:    true,
			},
			"access_token": schema.StringAttribute{
				Description: "Access token for the SnapCd API. Either this, or 'client_id' with 'client_secret' or 'federated_token_file', must be set. Can also be set via the SNAPCD_ACCESS_TOKEN environment variable.",
				Optional:    true,
			},
			"client_id": schema.StringAttribute{
				Description: "Client ID for a Service Principal to authenticate API calls with. Either this or 'access_token' must be set. Can also be set via the SNAPCD_CLIENT_ID environment variable.",
				Optional:    true,
			},
			"client_secret": schema.StringAttribute{
				Description: "Client Secret for a Service Principal to authenticate API calls with. Either this or 'access_token' must be set. Can also be set via the SNAPCD_CLIENT_SECRET environment variable.",
				Optional:    true,
			},
			"federated_token_file": schema.StringAttribute{
				Description: "Path to a file holding a token that matches a Federated Credential of the Service Principal named by 'client_id', for example a projected Kubernetes ServiceAccount token. Used when 'client_secret' is not set. Can also be set via the SNAPCD_FEDERATED_TOKEN_FILE environment variable.",
				Optional:    true,
			},
			"insecure_skip_verify": schema.BoolAttribute{
				Description: "Skip verifying the HTTPs certificate of the API. Can also be set via the SNAPCD_INSECURE_SKIP_VERIFY environment variable.",
				Optional:    true,
			},
			"health_check_interval_seconds": schema.Int64Attribute{
				Description: "Number of seconds to wait inbetween polling the /health endpoint of the API. Defaults to 10 seconds. Can also be set via the SNAPCD_HEALTH_CHECK_INTERVAL_SECONDS environment variable.",
				Optional:    true,
			},
			"health_check_timeout_seconds": schema.Int64Attribute{
				Description: "Number of seconds during which to continuously poll /health endpoint before timing out. Defaults to 60 seconds. Can also be set via the SNAPCD_HEALTH_CHECK_TIMEOUT_SECONDS environment variable.",
				Optional:    true,
			},
			"hold_modules": schema.BoolAttribute{
				Description: "Hold the Modules this run creates or changes, and every Module in the Namespaces and Stacks it changes, so that none of their jobs start until the run has finished writing. The hold is kept alive by a heartbeat while the provider runs and lapses on its own shortly after it exits, so parallel applies touching the same Modules keep it alive together. Defaults to true. Can also be set via the SNAPCD_HOLD_MODULES environment variable.",
				Optional:    true,
			},
			"hold_modules_heartbeat_interval_seconds": schema.Int64Attribute{
				Description: "Number of seconds between the heartbeats that keep Module holds alive. Unset, the server's default is used. The server keeps it within its own limits, and warns once if it had to change it. Can also be set via the SNAPCD_HOLD_MODULES_HEARTBEAT_INTERVAL_SECONDS environment variable.",
				Optional:    true,
			},
			"hold_modules_heartbeat_buffer_seconds": schema.Int64Attribute{
				Description: "Number of seconds a hold outlasts the heartbeat interval before it lapses. Unset, the server's default is used. The server keeps it within its own limits, and warns once if it had to change it. Can also be set via the SNAPCD_HOLD_MODULES_HEARTBEAT_BUFFER_SECONDS environment variable.",
				Optional:    true,
			},
		},
	}
}

func (p *snapcdProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Snapcd client")

	// Retrieve provider data from configuration
	var config snapcdProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	//////
	// insecure_skip_verify
	//////

	if config.InsecureSkipVerify.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("insecure_skip_verify"),
			"Unknown Snapcd InsecureSkipVerify",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd InsecureSkipVerify. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_INSECURE_SKIP_VERIFY environment variable.",
		)
	}

	insecure_skip_verify := false
	insecure_skip_verify_set := !config.InsecureSkipVerify.IsNull() || os.Getenv("SNAPCD_INSECURE_SKIP_VERIFY") != ""
	if !config.InsecureSkipVerify.IsNull() {
		insecure_skip_verify = config.InsecureSkipVerify.ValueBool()
	} else {
		insecure_skip_verify, _ = utils.GetEnvBool("SNAPCD_INSECURE_SKIP_VERIFY", false)
	}

	//////
	// url
	//////

	if config.Url.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("url"),
			"Unknown Snapcd Url",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd Url. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_URL environment variable.",
		)
	}

	url := "https://snapcd.io"
	url_set := !config.Url.IsNull() || os.Getenv("SNAPCD_URL") != ""

	if envUrl := os.Getenv("SNAPCD_URL"); envUrl != "" {
		url = envUrl
	}

	if !config.Url.IsNull() {
		url = config.Url.ValueString()
	}

	//////
	// organization_id
	//////

	if config.OrganizationId.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("organization_id"),
			"Unknown Snapcd Organization ID",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd Organization ID. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_ORGANIZATION_ID environment variable.",
		)
	}

	organization_id := os.Getenv("SNAPCD_ORGANIZATION_ID")

	if !config.OrganizationId.IsNull() {
		organization_id = config.OrganizationId.ValueString()
	}

	//////
	// access_token
	//////

	if config.AccessToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("access_token"),
			"Unknown Snapcd AccessToken",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd AccessToken. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_ACCESS_TOKEN environment variable.",
		)
	}

	access_token := os.Getenv("SNAPCD_ACCESS_TOKEN")

	if !config.AccessToken.IsNull() {
		access_token = config.AccessToken.ValueString()
	}

	//////
	// client_id
	//////

	if config.ClientId.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Unknown Snapcd AccessToken",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd AccessToken. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_CLIENT_ID environment variable.",
		)
	}

	client_id := os.Getenv("SNAPCD_CLIENT_ID")

	if !config.ClientId.IsNull() {
		client_id = config.ClientId.ValueString()
	}

	//////
	// client_secret
	//////

	if config.ClientSecret.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_secret "),
			"Unknown Snapcd AccessToken",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd ClientSecret. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_CLIENT_SECRET  environment variable.",
		)
	}

	client_secret := os.Getenv("SNAPCD_CLIENT_SECRET")

	if !config.ClientSecret.IsNull() {
		client_secret = config.ClientSecret.ValueString()
	}

	//////
	// federated_token_file
	//////

	if config.FederatedTokenFile.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("federated_token_file"),
			"Unknown Snapcd FederatedTokenFile",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd FederatedTokenFile. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_FEDERATED_TOKEN_FILE environment variable.",
		)
	}

	federated_token_file := os.Getenv("SNAPCD_FEDERATED_TOKEN_FILE")

	if !config.FederatedTokenFile.IsNull() {
		federated_token_file = config.FederatedTokenFile.ValueString()
	}

	//////
	// null checks
	//////

	if access_token == "" && client_id != "" && client_secret == "" && federated_token_file == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("client_id"),
			"Missing Snapcd API authentication credentials",
			"The provider cannot create the Snapcd API client as client_id is set without client_secret or federated_token_file. "+
				"Set one of them in the configuration, or use SNAPCD_CLIENT_SECRET or SNAPCD_FEDERATED_TOKEN_FILE. If either is already set, ensure the value is not empty.",
		)
	}

	//////
	// snapcd CLI: used when no credentials are configured, as the azurerm provider uses the Azure CLI
	//////

	var cli_token *snapcd.CliToken
	cli_failed := false
	if access_token == "" && client_id == "" {
		token, err := snapcd.GetCliToken(ctx)
		if err != nil {
			cli_failed = true
			resp.Diagnostics.AddAttributeError(
				path.Root("access_token"),
				"Missing Snapcd API authentication credentials",
				"The provider cannot create the Snapcd API client: "+err.Error(),
			)
		} else {
			cli_token = token
			if !url_set {
				url = token.Url
			} else if strings.TrimSuffix(url, "/") != strings.TrimSuffix(token.Url, "/") {
				resp.Diagnostics.AddAttributeWarning(
					path.Root("url"),
					"Snapcd URL differs from the snapcd CLI context",
					fmt.Sprintf("The provider calls %s with a token the snapcd CLI issued for %s. Switch the CLI context, or remove url from the configuration.", url, token.Url),
				)
			}
			if organization_id == "" {
				organization_id = token.OrganizationId
			}
			if !insecure_skip_verify_set {
				insecure_skip_verify = token.InsecureSkipVerify
			}
		}
	}

	if organization_id == "" && !cli_failed {
		resp.Diagnostics.AddAttributeError(
			path.Root("organization_id"),
			"Missing Snapcd Organization ID",
			"The provider cannot create the Snapcd API client as there is a missing or empty value for the Snapcd Organization ID. "+
				"Set the organization_id value in the configuration or use the SNAPCD_ORGANIZATION_ID environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	//////
	// health_check_interval_seconds
	//////

	if config.HealthCheckIntervalSeconds.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("health_check_interval_seconds"),
			"Unknown Snapcd HealthCheckIntervalSeconds",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd HealthCheckIntervalSeconds. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_HEALTH_CHECK_INTERVAL_SECONDS environment variable.",
		)
	}

	health_check_interval_seconds_string, exists := os.LookupEnv("SNAPCD_HEALTH_CHECK_INTERVAL_SECONDS")

	if !exists {
		health_check_interval_seconds_string = "10"
	}

	// Try to convert it to an integer
	health_check_interval_seconds, err := strconv.Atoi(health_check_interval_seconds_string)

	// If there's an error converting the variable, print an error message and exit
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("health_check_interval_seconds"),
			"Ivalid Snapcd API HealthCheckIntervalSeconds",
			"The provider cannot create the Snapcd API client as there an invalid value for Snapcd API HealthCheckIntervalSeconds. "+
				"Set the health_check_interval_seconds value to a valid integer in the configuration or use the SNAPCD_HEALTH_CHECK_INTERVAL_SECONDS environment variable. "+
				"If either is already set, ensure the value is a valid integer.",
		)
	}

	if !config.HealthCheckIntervalSeconds.IsNull() {
		health_check_interval_seconds = int(config.HealthCheckIntervalSeconds.ValueInt64())
	}

	//////
	// health_check_timeout_seconds
	//////

	if config.HealthCheckTimeoutSeconds.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("health_check_timeout_seconds"),
			"Unknown Snapcd HealthCheckTimeoutSeconds",
			"The provider cannot create the Snapcd API client as there is an unknown configuration value for the Snapcd HealthCheckTimeoutSeconds. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SNAPCD_HEALTH_CHECK_TIMEOUT_SECONDS environment variable.",
		)
	}

	health_check_timeout_seconds_string, exists := os.LookupEnv("SNAPCD_HEALTH_CHECK_TIMEOUT_SECONDS")

	if !exists {
		health_check_timeout_seconds_string = "60"
	}

	// Try to convert it to an integer
	health_check_timeout_seconds, err := strconv.Atoi(health_check_timeout_seconds_string)

	// If there's an error converting the variable, print an error message and exit
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("health_check_timeout_seconds"),
			"Ivalid Snapcd API HealthCheckTimeoutSeconds",
			"The provider cannot create the Snapcd API client as there an invalid value for Snapcd API HealthCheckTimeoutSeconds. "+
				"Set the health_check_timeout_seconds value to a valid integer in the configuration or use the SNAPCD_HEALTH_CHECK_TIMEOUT_SECONDS environment variable. "+
				"If either is already set, ensure the value is a valid integer.",
		)
	}

	if !config.HealthCheckIntervalSeconds.IsNull() {
		health_check_timeout_seconds = int(config.HealthCheckTimeoutSeconds.ValueInt64())
	}

	//////
	// hold_modules
	//////

	hold_modules, err := utils.GetEnvBool("SNAPCD_HOLD_MODULES", true)
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("hold_modules"),
			"Invalid Snapcd HoldModules",
			"The SNAPCD_HOLD_MODULES environment variable must be true or false.",
		)
	}
	if !config.HoldModules.IsNull() && !config.HoldModules.IsUnknown() {
		hold_modules = config.HoldModules.ValueBool()
	}

	var hold_modules_heartbeat_interval_seconds *int
	if v, exists := os.LookupEnv("SNAPCD_HOLD_MODULES_HEARTBEAT_INTERVAL_SECONDS"); exists {
		if parsed, err := strconv.Atoi(v); err == nil {
			hold_modules_heartbeat_interval_seconds = &parsed
		} else {
			resp.Diagnostics.AddAttributeError(
				path.Root("hold_modules_heartbeat_interval_seconds"),
				"Invalid Snapcd HoldModulesHeartbeatIntervalSeconds",
				"The SNAPCD_HOLD_MODULES_HEARTBEAT_INTERVAL_SECONDS environment variable must be a whole number of seconds.",
			)
		}
	}
	if !config.HoldModulesHeartbeatIntervalSeconds.IsNull() && !config.HoldModulesHeartbeatIntervalSeconds.IsUnknown() {
		interval := int(config.HoldModulesHeartbeatIntervalSeconds.ValueInt64())
		hold_modules_heartbeat_interval_seconds = &interval
	}

	var hold_modules_heartbeat_buffer_seconds *int
	if v, exists := os.LookupEnv("SNAPCD_HOLD_MODULES_HEARTBEAT_BUFFER_SECONDS"); exists {
		if parsed, err := strconv.Atoi(v); err == nil {
			hold_modules_heartbeat_buffer_seconds = &parsed
		} else {
			resp.Diagnostics.AddAttributeError(
				path.Root("hold_modules_heartbeat_buffer_seconds"),
				"Invalid Snapcd HoldModulesHeartbeatBufferSeconds",
				"The SNAPCD_HOLD_MODULES_HEARTBEAT_BUFFER_SECONDS environment variable must be a whole number of seconds.",
			)
		}
	}
	if !config.HoldModulesHeartbeatBufferSeconds.IsNull() && !config.HoldModulesHeartbeatBufferSeconds.IsUnknown() {
		buffer := int(config.HoldModulesHeartbeatBufferSeconds.ValueInt64())
		hold_modules_heartbeat_buffer_seconds = &buffer
	}

	// return if has error

	if resp.Diagnostics.HasError() {
		return
	}

	// set fields in context
	ctx = tflog.SetField(ctx, "insecure_skip_verify", insecure_skip_verify)
	ctx = tflog.SetField(ctx, "snapcd_url", url)
	ctx = tflog.SetField(ctx, "organization_id", organization_id)
	ctx = tflog.SetField(ctx, "health_check_interval_seconds", health_check_interval_seconds)
	ctx = tflog.SetField(ctx, "health_check_timeout_seconds", health_check_timeout_seconds)
	ctx = tflog.SetField(ctx, "hold_modules", hold_modules)
	ctx = tflog.SetField(ctx, "access_token", access_token)
	ctx = tflog.SetField(ctx, "client_id", client_id)
	ctx = tflog.SetField(ctx, "client_secret", client_secret)
	ctx = tflog.SetField(ctx, "federated_token_file", federated_token_file)

	tflog.Debug(ctx, "Creating Snapcd client")

	// Create a new Snapcd client using the configuration values
	client, err := snapcd.CreateClient(url, organization_id, insecure_skip_verify, health_check_interval_seconds, health_check_timeout_seconds, access_token, client_id, client_secret, federated_token_file, cli_token, snapcd.ModuleHoldSettings{
		Enabled:                  hold_modules,
		HeartbeatIntervalSeconds: hold_modules_heartbeat_interval_seconds,
		HeartbeatBufferSeconds:   hold_modules_heartbeat_buffer_seconds,
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Snapcd API Client",
			"An unexpected error occurred when creating the Snapcd API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Snapcd Client Error: "+err.Error(),
		)
		return
	}

	// Make the Snapcd client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = client
	resp.ResourceData = client

	tflog.Info(ctx, "Configured Snapcd client", map[string]any{"success": true})
}

// DataSources defines the data sources implemented in the provider.
func (p *snapcdProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{

		namespace.NamespaceDataSource,
		module.ModuleDataSource,
		stack.StackDataSource,
		runner.RunnerDataSource,
		agent.AgentDataSource,
		runner.SourceRefresherPreselectionDataSource,
		module.DependsOnModuleDataSource,

		identity.ServicePrincipalDataSource,
		identity.GroupDataSource,
		identity.UserDataSource,

		integration.IntegrationDataSource,
		state_store.StateStoreDataSource,

		module_input.ModuleInputFromLiteralDataSource,
		module_input.ModuleInputFromDefinitionDataSource,
		module_input.ModuleInputUnsetDataSource,
		module_input.ModuleInputFromNamespaceDataSource,
		module_input.ModuleInputFromOutputDataSource,
		module_input.ModuleInputFromOutputSetDataSource,
		module_input.ModuleInputFromSecretDataSource,

		namespace_input.NamespaceInputFromLiteralDataSource,
		namespace_input.NamespaceInputFromDefinitionDataSource,
		namespace_input.NamespaceInputUnsetDataSource,
		namespace_input.NamespaceInputFromSecretDataSource,

		secret.StackSecretDataSource,
		secret.NamespaceSecretDataSource,
		secret.ModuleSecretDataSource,

		extra_files.NamespaceExtraFileDataSource,
		extra_files.ModuleExtraFileDataSource,
		trigger_paths.NamespaceAdditionalTriggerPathDataSource,
		trigger_paths.ModuleAdditionalTriggerPathDataSource,
		policies.ModuleTerraformInlinePolicyDataSource,
		policies.ModuleTerraformRemotePolicyDataSource,
		policies.ModuleTerraformLocalPolicyDataSource,
		policies.ModulePulumiInlinePolicyDataSource,
		policies.ModulePulumiRemotePolicyDataSource,
		policies.ModulePulumiLocalPolicyDataSource,
		policies.NamespaceTerraformInlinePolicyDataSource,
		policies.NamespaceTerraformRemotePolicyDataSource,
		policies.NamespaceTerraformLocalPolicyDataSource,
		policies.NamespacePulumiInlinePolicyDataSource,
		policies.NamespacePulumiRemotePolicyDataSource,
		policies.NamespacePulumiLocalPolicyDataSource,
	}
}

// Resources defines the resources implemented in the provider.
func (p *snapcdProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{

		namespace.NamespaceResource,
		module.ModuleResource,
		stack.StackResource,
		runner.RunnerResource,
		agent.AgentResource,
		state_store.StateStoreResource,
		runner.SourceRefresherPreselectionResource,
		module.DependsOnModuleResource,

		identity.ServicePrincipalResource,
		identity.ServicePrincipalFederatedCredentialResource,
		identity.GroupResource,
		identity.GroupMemberResource,

		module_input.ModuleInputFromLiteralResource,
		module_input.ModuleInputFromDefinitionResource,
		module_input.ModuleInputUnsetResource,
		module_input.ModuleInputFromNamespaceResource,
		module_input.ModuleInputFromOutputResource,
		module_input.ModuleInputFromOutputSetResource,
		module_input.ModuleInputFromSecretResource,

		output.ModuleOutputDownstreamRestrictionResource,
		output.OutputSetModuleSupplyResource,
		output.OutputSetNamespaceSupplyResource,
		output.OutputModuleSupplyResource,
		output.OutputNamespaceSupplyResource,

		namespace_input.NamespaceInputFromLiteralResource,
		namespace_input.NamespaceInputFromDefinitionResource,
		namespace_input.NamespaceInputUnsetResource,
		namespace_input.NamespaceInputFromSecretResource,

		role_assignments.OrganizationRoleAssignmentResource,
		role_assignments.StackRoleAssignmentResource,
		role_assignments.NamespaceRoleAssignmentResource,
		role_assignments.ModuleRoleAssignmentResource,
		role_assignments.RunnerRoleAssignmentResource,
		role_assignments.AgentRoleAssignmentResource,
		role_assignments.StateStoreRoleAssignmentResource,

		runner.RunnerStackSupplyResource,
		runner.RunnerNamespaceSupplyResource,
		runner.RunnerModuleSupplyResource,

		agent.AgentStackSupplyResource,
		agent.AgentNamespaceSupplyResource,
		agent.AgentModuleSupplyResource,

		missions.OrganizationMissionResource,
		missions.StackMissionResource,
		missions.NamespaceMissionResource,
		missions.ModuleMissionResource,

		integration.IntegrationModuleSupplyResource,
		integration.IntegrationNamespaceSupplyResource,
		integration.IntegrationStackSupplyResource,
		integration.IntegrationRoleAssignmentResource,
		integration_events.OrganizationIntegrationEventResource,
		integration_events.StackIntegrationEventResource,
		integration_events.NamespaceIntegrationEventResource,
		integration_events.ModuleIntegrationEventResource,

		extra_files.NamespaceExtraFileResource,
		extra_files.ModuleExtraFileResource,
		trigger_paths.NamespaceAdditionalTriggerPathResource,
		trigger_paths.ModuleAdditionalTriggerPathResource,
		policies.ModuleTerraformInlinePolicyResource,
		policies.ModuleTerraformRemotePolicyResource,
		policies.ModuleTerraformLocalPolicyResource,
		policies.ModulePulumiInlinePolicyResource,
		policies.ModulePulumiRemotePolicyResource,
		policies.ModulePulumiLocalPolicyResource,
		policies.NamespaceTerraformInlinePolicyResource,
		policies.NamespaceTerraformRemotePolicyResource,
		policies.NamespaceTerraformLocalPolicyResource,
		policies.NamespacePulumiInlinePolicyResource,
		policies.NamespacePulumiRemotePolicyResource,
		policies.NamespacePulumiLocalPolicyResource,

		engine_flags.NamespacePulumiFlagResource,
		engine_flags.NamespacePulumiArrayFlagResource,
		engine_flags.ModulePulumiFlagResource,
		engine_flags.ModulePulumiArrayFlagResource,

		engine_flags.NamespaceTerraformFlagResource,
		engine_flags.NamespaceTerraformArrayFlagResource,
		engine_flags.ModuleTerraformFlagResource,
		engine_flags.ModuleTerraformArrayFlagResource,

		hooks.ModuleHookResource,
		hooks.NamespaceHookResource,
	}
}
