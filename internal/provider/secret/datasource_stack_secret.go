package secret

import (
	"terraform-provider-snapcd/internal/provider/openapidocs"
	"terraform-provider-snapcd/internal/validators"

	"fmt"
	"net/url"

	"context"

	snapcd "terraform-provider-snapcd/client"
	utils "terraform-provider-snapcd/utils"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var stackSecretDefaultError = fmt.Sprintf("snapcd_stack_secret error")

var stackSecretEndpoint = "/StackSecret"

type stackSecretModel struct {
	Name    types.String `tfsdk:"name"`
	Id      types.String `tfsdk:"id"`
	StackId types.String `tfsdk:"stack_id"`
}

var _ datasource.DataSource = (*stackSecretDataSource)(nil)

func StackSecretDataSource() datasource.DataSource {
	return &stackSecretDataSource{}
}

type stackSecretDataSource struct {
	client *snapcd.Client
}

func (r *stackSecretDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *stackSecretDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_stack_secret"
}

func (d *stackSecretDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Secrets --- Deprecated. Use the snapcd_namespace_secret data source, with the id the Stack had as namespace_id. Look up an existing Secret (Scoped to Stack) by name to obtain its ID. Returns name, ID and stack_id only." + "\n\n## Required permissions\n\n" + openapidocs.DataSourceMetadataPermissions["StackSecret"],
		DeprecationMessage:  "Use the snapcd_namespace_secret data source, with the id the Stack had as namespace_id.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: openapidocs.StackSecretMetadataReadDto_Id,
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.StackSecretMetadataReadDto_Name,
				Validators: []validator.String{
					validators.NotBlank(),
				},
			},
			"stack_id": schema.StringAttribute{
				Required:    true,
				Description: openapidocs.StackSecretMetadataReadDto_StackId,
			},
		},
	}
}

func (d *stackSecretDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data stackSecretModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpError := d.client.Get(fmt.Sprintf("%s/Metadata/ByName/%s", stackSecretEndpoint, url.PathEscape(data.Name.ValueString())))
	var err error
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}

	if err != nil {
		resp.Diagnostics.AddError(stackSecretDefaultError, "Error creating calling GET, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data)

	if err != nil {
		resp.Diagnostics.AddError(stackSecretDefaultError, "Failed to convert map to struct: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
