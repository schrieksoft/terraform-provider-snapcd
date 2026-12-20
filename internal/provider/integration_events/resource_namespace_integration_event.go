package integration_events

import (
	"terraform-provider-snapcd/internal/provider/openapidocs"

	"fmt"

	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	snapcd "terraform-provider-snapcd/client"
	utils "terraform-provider-snapcd/utils"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

var namespaceIntegrationEventDefaultError = fmt.Sprintf("snapcd_namespace_integration_event error")

var _ resource.Resource = (*namespaceIntegrationEventResource)(nil)

func NamespaceIntegrationEventResource() resource.Resource {
	return &namespaceIntegrationEventResource{}
}

type namespaceIntegrationEventResource struct {
	client *snapcd.Client
}

func (r *namespaceIntegrationEventResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *namespaceIntegrationEventResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_namespace_integration_event"
}

// ! Category: Integration
type namespaceIntegrationEventModel struct {
	Id            types.String `tfsdk:"id"`
	NamespaceId   types.String `tfsdk:"namespace_id"`
	IntegrationId types.String `tfsdk:"integration_id"`
	Trigger       types.String `tfsdk:"trigger"`
	Template      types.String `tfsdk:"template"`
	Filter        types.String `tfsdk:"filter"`
	IsDisabled    types.Bool   `tfsdk:"is_disabled"`
}

func (r *namespaceIntegrationEventResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Integration Events --- Manages a namespace-scoped Integration Event in Snap CD." + "\n\n## Required permissions\n\n" + openapidocs.ResourcePermissions["NamespaceIntegrationEvent"],
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: openapidocs.NamespaceIntegrationEventReadDto_Id,
			},
			"namespace_id": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.NamespaceIntegrationEventCreateDto_NamespaceId,
			},
			"integration_id": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.NamespaceIntegrationEventCreateDto_IntegrationId,
			},
			"trigger": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.OneOf(openapidocs.IntegrationTriggerValues...),
				},
				Description: openapidocs.NamespaceIntegrationEventCreateDto_Trigger,
			},
			"template": schema.StringAttribute{
				Optional:    true,
				Description: openapidocs.NamespaceIntegrationEventCreateDto_Template,
			},
			"filter": schema.StringAttribute{
				Optional:    true,
				Description: openapidocs.NamespaceIntegrationEventCreateDto_Filter,
			},
			"is_disabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: openapidocs.NamespaceIntegrationEventCreateDto_IsDisabled,
			},
		},
	}
}

func (r *namespaceIntegrationEventResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data namespaceIntegrationEventModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	jsonMap, err := utils.PlanToJson(data, []string{"id"})
	if err != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Failed to convert plan to json: "+err.Error())
		return
	}

	result, httpError := r.client.Post(namespaceIntegrationEventEndpoint, jsonMap)
	if httpError != nil && httpError.StatusCode == snapcd.Status442EntityAlreadyExists {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "The resource you are trying to create already exists. To manage it with terraform you must import it")
		return
	}
	if httpError != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Error calling POST, unexpected error: "+httpError.Error.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)
	if err != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *namespaceIntegrationEventResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data namespaceIntegrationEventModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpError := r.client.Get(fmt.Sprintf("%s/%s", namespaceIntegrationEventEndpoint, data.Id.ValueString()))
	if httpError != nil && httpError.StatusCode == snapcd.Status441EntityNotFound {
		utils.ExternallyDeleted(ctx, &resp.Diagnostics, "snapcd_namespace_integration_event", data.Id.ValueString())
		resp.State.RemoveResource(ctx)
		return
	}
	if httpError != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Error calling GET, unexpected error: "+httpError.Error.Error())
		return
	}

	err := utils.JsonToPlan(result, &data)
	if err != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *namespaceIntegrationEventResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data namespaceIntegrationEventModel
	var state namespaceIntegrationEventModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	jsonMap, err := utils.PlanToJson(data)
	if err != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Failed to convert plan to json: "+err.Error())
		return
	}

	result, httpError := r.client.Put(fmt.Sprintf("%s/%s", namespaceIntegrationEventEndpoint, state.Id.ValueString()), jsonMap)
	if httpError != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Error calling PUT, unexpected error: "+httpError.Error.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)
	if err != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *namespaceIntegrationEventResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data namespaceIntegrationEventModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, httpError := r.client.Delete(fmt.Sprintf("%s/%s", namespaceIntegrationEventEndpoint, data.Id.ValueString()))
	if httpError != nil && httpError.StatusCode == snapcd.Status441EntityNotFound {
		resp.State.RemoveResource(ctx)
		return
	}
	if httpError != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Error calling DELETE, unexpected error: "+httpError.Error.Error())
		return
	}
}

func (r *namespaceIntegrationEventResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data namespaceIntegrationEventModel

	result, httpError := r.client.Get(fmt.Sprintf("%s/%s", namespaceIntegrationEventEndpoint, req.ID))
	if httpError != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Error calling GET, unexpected error: "+httpError.Error.Error())
		return
	}

	err := utils.JsonToPlan(result, &data)
	if err != nil {
		resp.Diagnostics.AddError(namespaceIntegrationEventDefaultError, "Failed to convert json to plan: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

var _ resource.ResourceWithMoveState = (*namespaceIntegrationEventResource)(nil)

func (r *namespaceIntegrationEventResource) MoveState(ctx context.Context) []resource.StateMover {
	return []resource.StateMover{
		utils.MoveFrom("snapcd_stack_integration_event", StackIntegrationEventResource(), func(from stackIntegrationEventModel) namespaceIntegrationEventModel {
			return namespaceIntegrationEventModel{Id: from.Id, NamespaceId: from.StackId, IntegrationId: from.IntegrationId, Trigger: from.Trigger, Template: from.Template, Filter: from.Filter, IsDisabled: from.IsDisabled}
		}),
	}
}
