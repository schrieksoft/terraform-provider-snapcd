package namespace

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"terraform-provider-snapcd/internal/provider/openapidocs"
	"terraform-provider-snapcd/internal/provider/stack"

	"fmt"
	"strings"

	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	snapcd "terraform-provider-snapcd/client"
	utils "terraform-provider-snapcd/utils"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var namespaceDefaultError = fmt.Sprintf("snapcd_namespace error")

var namespaceEndpoint = "/Namespace"

var _ resource.Resource = (*namespaceResource)(nil)

func NamespaceResource() resource.Resource {
	return &namespaceResource{}
}

type namespaceResource struct {
	client *snapcd.Client
}

// Configure adds the provider configured client to the resource.
func (r *namespaceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*snapcd.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *snapcd.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

// ! Category: Namespace
type namespaceModel struct {
	Name                                              types.String `tfsdk:"name"`
	Id                                                types.String `tfsdk:"id"`
	StackId                                           types.String `tfsdk:"stack_id"`
	ParentNamespaceId                                 types.String `tfsdk:"parent_namespace_id"`
	Number                                            types.Int64  `tfsdk:"number"`
	DefaultEngine                                     types.String `tfsdk:"default_engine"`
	DefaultApplyApprovalThreshold                     types.Int64  `tfsdk:"default_apply_approval_threshold"`
	DefaultDestroyApprovalThreshold                   types.Int64  `tfsdk:"default_destroy_approval_threshold"`
	DefaultStateMigrationApprovalThreshold            types.Int64  `tfsdk:"default_state_migration_approval_threshold"`
	DefaultApprovalTimeoutMinutes                     types.Int64  `tfsdk:"default_approval_timeout_minutes"`
	DefaultCleanInitEnabled                           types.Bool   `tfsdk:"default_clean_init_enabled"`
	DefaultTriggerPathFilterEnabled                   types.Bool   `tfsdk:"default_trigger_path_filter_enabled"`
	DefaultDriftCheckEnabled                          types.Bool   `tfsdk:"default_drift_check_enabled"`
	DefaultDriftCheckIntervalMinutes                  types.Int64  `tfsdk:"default_drift_check_interval_minutes"`
	TriggerBehaviourOnModified                        types.String `tfsdk:"trigger_behaviour_on_modified"`
	DefaultOutputSetDownstreamRestriction             types.String `tfsdk:"default_output_set_downstream_restriction"`
	DefaultOutputSetDownstreamRestrictionExemption    types.String `tfsdk:"default_output_set_downstream_restriction_exemption"`
	IgnoreInheritedExtraFiles                         types.Bool   `tfsdk:"ignore_inherited_extra_files"`
	IgnoreInheritedFlags                              types.Bool   `tfsdk:"ignore_inherited_flags"`
	IgnoreInheritedHooks                              types.Bool   `tfsdk:"ignore_inherited_hooks"`
	IgnoreInheritedPolicies                           types.Bool   `tfsdk:"ignore_inherited_policies"`
	IgnoreInheritedMissions                           types.Bool   `tfsdk:"ignore_inherited_missions"`
	IgnoreInheritedIntegrationEvents                  types.Bool   `tfsdk:"ignore_inherited_integration_events"`
	IgnoreInheritedTriggerPaths                       types.Bool   `tfsdk:"ignore_inherited_trigger_paths"`
	OverrideOnCleanInitEnabled                        types.String `tfsdk:"override_on_clean_init_enabled"`
	OverrideOnTriggerPathFilterEnabled                types.String `tfsdk:"override_on_trigger_path_filter_enabled"`
	OverrideOnApplyApprovalThreshold                  types.String `tfsdk:"override_on_apply_approval_threshold"`
	OverrideOnDestroyApprovalThreshold                types.String `tfsdk:"override_on_destroy_approval_threshold"`
	OverrideOnStateMigrationApprovalThreshold         types.String `tfsdk:"override_on_state_migration_approval_threshold"`
	OverrideOnDriftCheckEnabled                       types.String `tfsdk:"override_on_drift_check_enabled"`
	OverrideOnOutputSetDownstreamRestriction          types.String `tfsdk:"override_on_output_set_downstream_restriction"`
	OverrideOnOutputSetDownstreamRestrictionExemption types.String `tfsdk:"override_on_output_set_downstream_restriction_exemption"`
	OverrideOnApprovalTimeoutMinutes                  types.String `tfsdk:"override_on_approval_timeout_minutes"`
	OverrideOnEngine                                  types.String `tfsdk:"override_on_engine"`
	OverrideOnDriftCheckIntervalMinutes               types.String `tfsdk:"override_on_drift_check_interval_minutes"`
}

const (
	DescNamespaceDefault = "All modules in this Namespace will use this value, unless explicitly overriden on the Module itself."
)

func (r *namespaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_namespace"
}

func (r *namespaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Namespaces --- Manages a Namespace in Snap CD." + "\n\n## Required permissions\n\n" + openapidocs.ResourcePermissions["Namespace"],
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: openapidocs.NamespaceReadDto_Id,
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.NamespaceCreateDto_Name,
			},
			"stack_id": schema.StringAttribute{
				Optional:           true,
				Description:        "Deprecated. Use `parent_namespace_id` with the same value.",
				DeprecationMessage: "Use parent_namespace_id with the same value. A Stack is now a Namespace with no parent.",
				Validators: []validator.String{
					stringvalidator.ConflictsWith(path.MatchRoot("parent_namespace_id")),
				},
			},
			"parent_namespace_id": schema.StringAttribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_ParentNamespaceId,
			},
			"number": schema.Int64Attribute{
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Description: openapidocs.NamespaceReadDto_Number,
			},
			"default_clean_init_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultCleanInitEnabled,
			},
			"default_trigger_path_filter_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultTriggerPathFilterEnabled,
			},
			"default_drift_check_enabled": schema.BoolAttribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultDriftCheckEnabled,
			},
			"default_drift_check_interval_minutes": schema.Int64Attribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultDriftCheckIntervalMinutes,
			},

			"default_engine": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.StateManagementEngineValues...),
				},
				Description: openapidocs.NamespaceCreateDto_DefaultEngine,
			},
			"default_apply_approval_threshold": schema.Int64Attribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultApplyApprovalThreshold,
			},

			"default_destroy_approval_threshold": schema.Int64Attribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultDestroyApprovalThreshold,
			},

			"default_state_migration_approval_threshold": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1),
				Description: openapidocs.NamespaceCreateDto_DefaultStateMigrationApprovalThreshold,
			},

			"default_approval_timeout_minutes": schema.Int64Attribute{
				Optional:    true,
				Description: openapidocs.NamespaceCreateDto_DefaultApprovalTimeoutMinutes,
			},

			"trigger_behaviour_on_modified": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_TriggerBehaviourOnModified,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.NamespaceTriggerBehaviourValues...),
				},
				Default: stringdefault.StaticString("DoNotTrigger"),
			},
			"default_output_set_downstream_restriction": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OutputSetDownstreamRestrictionValues...),
				},
				Description: openapidocs.NamespaceCreateDto_DefaultOutputSetDownstreamRestriction,
			},
			"default_output_set_downstream_restriction_exemption": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OutputSetDownstreamRestrictionExemptionValues...),
				},
				Description: openapidocs.NamespaceCreateDto_DefaultOutputSetDownstreamRestrictionExemption,
			},
			"ignore_inherited_extra_files": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedExtraFiles,
				Default:     booldefault.StaticBool(false),
			},
			"ignore_inherited_flags": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedFlags,
				Default:     booldefault.StaticBool(false),
			},
			"ignore_inherited_hooks": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedHooks,
				Default:     booldefault.StaticBool(false),
			},
			"ignore_inherited_policies": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedPolicies,
				Default:     booldefault.StaticBool(false),
			},
			"ignore_inherited_missions": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedMissions,
				Default:     booldefault.StaticBool(false),
			},
			"ignore_inherited_integration_events": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedIntegrationEvents,
				Default:     booldefault.StaticBool(false),
			},
			"ignore_inherited_trigger_paths": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceCreateDto_IgnoreInheritedTriggerPaths,
				Default:     booldefault.StaticBool(false),
			},
			"override_on_clean_init_enabled": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnCleanInitEnabled,
			},
			"override_on_trigger_path_filter_enabled": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnTriggerPathFilterEnabled,
			},
			"override_on_apply_approval_threshold": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnApplyApprovalThreshold,
			},
			"override_on_destroy_approval_threshold": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnDestroyApprovalThreshold,
			},
			"override_on_state_migration_approval_threshold": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnStateMigrationApprovalThreshold,
			},
			"override_on_drift_check_enabled": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnDriftCheckEnabled,
			},
			"override_on_output_set_downstream_restriction": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnOutputSetDownstreamRestriction,
			},
			"override_on_output_set_downstream_restriction_exemption": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OrderedOverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnOutputSetDownstreamRestrictionExemption,
			},
			"override_on_approval_timeout_minutes": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnApprovalTimeoutMinutes,
			},
			"override_on_engine": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnEngine,
			},
			"override_on_drift_check_interval_minutes": schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.OverridePolicyValues...),
				},
				Description: openapidocs.NamespaceCreateDto_OverrideOnDriftCheckIntervalMinutes,
			},
		},
	}
}

func (r *namespaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data namespaceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	namedByStack := !data.StackId.IsNull()

	jsonMap, err := utils.PlanToJson(data, []string{"id", "number"})
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert json to plan: "+err.Error())
	}

	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert plan to json: "+err.Error())
		return
	}

	result, httpError := r.client.Post(namespaceEndpoint, jsonMap)
	if httpError != nil && httpError.StatusCode == snapcd.Status442EntityAlreadyExists {
		resp.Diagnostics.AddError(namespaceDefaultError, "The resource you are trying to create already exists. To manage it with terraform you must import it")
		return
	}
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Error calling POST, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)
	settleParent(&data, result, namedByStack)

	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	// Save data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *namespaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data namespaceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	namedByStack := !data.StackId.IsNull()

	// Read API call logic
	result, httpError := r.client.Get(fmt.Sprintf("%s/%s", namespaceEndpoint, data.Id.ValueString()))
	if httpError != nil && httpError.StatusCode == snapcd.Status441EntityNotFound {
		utils.ExternallyDeleted(ctx, &resp.Diagnostics, "snapcd_namespace", data.Id.ValueString())
		resp.State.RemoveResource(ctx)
		return
	}
	var err error
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Error calling GET, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)
	settleParent(&data, result, namedByStack)

	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *namespaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data namespaceModel
	var state namespaceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Update API call logic
	namedByStack := !data.StackId.IsNull()

	jsonMap, err := utils.PlanToJson(data, []string{"number"})
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert json to plan: "+err.Error())
	}

	if warning := r.client.HoldNamespace(state.Id.ValueString()); warning != "" {
		resp.Diagnostics.AddWarning(snapcd.ModuleHoldWarningSummary, warning)
	}
	result, httpError := r.client.Put(fmt.Sprintf("%s/%s", namespaceEndpoint, state.Id.ValueString()), jsonMap)
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Error calling PUT, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)
	settleParent(&data, result, namedByStack)
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *namespaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data namespaceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Delete API call logic
	_, httpError := r.client.Delete(fmt.Sprintf("%s/%s", namespaceEndpoint, data.Id.ValueString()))
	if httpError != nil && httpError.StatusCode == snapcd.Status441EntityNotFound {
		// Resource was not found, so remove it from state
		resp.State.RemoveResource(ctx)
		return
	}
	var err error
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Error calling DELETE, unexpected error: "+err.Error())
		return
	}
}

func (r *namespaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data namespaceModel

	result, httpError := r.client.Get(fmt.Sprintf("%s/%s", namespaceEndpoint, req.ID))
	var err error
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Error calling GET, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)
	settleParent(&data, result, false)
	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	// Save updated data into Terraform state
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// The server answers with the parent under one name. It is kept in whichever attribute the
// configuration used, so a configuration that still says stack_id shows no difference.
func settleParent(data *namespaceModel, result map[string]interface{}, namedByStack bool) {
	parent := types.StringNull()
	for key, value := range result {
		if text, ok := value.(string); ok && strings.EqualFold(key, "parentNamespaceId") {
			parent = types.StringValue(text)
		}
	}

	if namedByStack {
		data.StackId = parent
		data.ParentNamespaceId = types.StringNull()
		return
	}

	data.StackId = types.StringNull()
	data.ParentNamespaceId = parent
}

var _ resource.ResourceWithMoveState = (*namespaceResource)(nil)

func (r *namespaceResource) MoveState(ctx context.Context) []resource.StateMover {
	return []resource.StateMover{
		// A Stack is the Namespace of the same id with no parent.
		utils.MoveFrom("snapcd_stack", stack.StackResource(), func(from stackState) namespaceModel {
			return namespaceModel{Id: from.Id, Name: from.Name, TriggerBehaviourOnModified: from.TriggerBehaviourOnModified}
		}),
	}
}

type stackState struct {
	Name                       types.String `tfsdk:"name"`
	Id                         types.String `tfsdk:"id"`
	TriggerBehaviourOnModified types.String `tfsdk:"trigger_behaviour_on_modified"`
}
