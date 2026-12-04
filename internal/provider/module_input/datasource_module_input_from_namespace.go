package module_input

import (
	"terraform-provider-snapcd/internal/provider/openapidocs"
	"terraform-provider-snapcd/internal/validators"

	"fmt"
	"net/url"

	"context"

	snapcd "terraform-provider-snapcd/client"
	utils "terraform-provider-snapcd/utils"

	"github.com/hashicorp/terraform-plugin-framework/datasource"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*moduleInputFromNamespaceDataSource)(nil)

func ModuleInputFromNamespaceDataSource() datasource.DataSource {
	return &moduleInputFromNamespaceDataSource{}
}

type moduleInputFromNamespaceDataSource struct {
	client *snapcd.Client
}

func (r *moduleInputFromNamespaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *moduleInputFromNamespaceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_module_input_from_namespace"
}

func (d *moduleInputFromNamespaceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Module Inputs --- Deprecated. A Module no longer selects Namespace inputs, so there is nothing for this to look up in new configurations. Use this data source to access information about an existing Module Input (From Namespace) in Snap CD." + "\n\n## Required permissions\n\n" + openapidocs.DataSourceMetadataPermissions["ModuleInputFromNamespace"],
		DeprecationMessage:  "A Module no longer selects Namespace inputs, so there is nothing for this to look up in new configurations.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: openapidocs.ModuleInputMetadataReadDto_Id,
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.ModuleInputMetadataReadDto_Name,
				Validators: []validator.String{
					validators.NotBlank(),
				},
			},
			"module_id": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.ModuleInputMetadataReadDto_ModuleId,
				Validators: []validator.String{
					validators.NotBlank(),
				},
			},
			"input_kind": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.ModuleInputFromNamespaceReadDto_InputKind,
			},
		},
	}
}

func (d *moduleInputFromNamespaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data moduleInputFromNamespaceMetadataModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpError := d.client.Get(fmt.Sprintf("%s/Metadata/%s/%s", moduleInputFromNamespaceEndpoint, url.PathEscape(data.ModuleId.ValueString()), url.PathEscape(data.Name.ValueString())))
	var err error
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}

	if err != nil {
		resp.Diagnostics.AddError(moduleInputFromNamespaceDefaultError, "Error creating calling GET, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)

	if err != nil {
		resp.Diagnostics.AddError(moduleInputFromNamespaceDefaultError, "Failed to convert map to struct: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Metadata only: a data source exists to resolve an ID, and narrowing it means a
// principal who may only discover the resource can still use it.
type moduleInputFromNamespaceMetadataModel struct {
	Id        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	ModuleId  types.String `tfsdk:"module_id"`
	InputKind types.String `tfsdk:"input_kind"`
}
