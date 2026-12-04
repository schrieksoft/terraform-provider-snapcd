package namespace

import (
	"terraform-provider-snapcd/internal/provider/openapidocs"
	"terraform-provider-snapcd/internal/validators"

	"fmt"
	"net/url"

	"context"

	snapcd "terraform-provider-snapcd/client"
	utils "terraform-provider-snapcd/utils"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*namespaceDataSource)(nil)

func NamespaceDataSource() datasource.DataSource {
	return &namespaceDataSource{}
}

type namespaceDataSource struct {
	client *snapcd.Client
}

func (r *namespaceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *namespaceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_namespace"
}

func (d *namespaceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Namespaces --- Look up an existing Namespace to obtain its ID: by `number`, by `name` at the top level, or by `name` inside `parent_namespace_id`. Returns name and ID only." + "\n\n## Required permissions\n\n" + openapidocs.DataSourceMetadataPermissions["Namespace"],
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: openapidocs.NamespaceMetadataReadDto_Id,
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: openapidocs.NamespaceMetadataReadDto_Name + " Set this or `number`. Alone it finds a Namespace at the top level; with `parent_namespace_id` it finds one inside that Namespace.",
				Validators: []validator.String{
					validators.NotBlank(),
					stringvalidator.ExactlyOneOf(path.MatchRoot("number")),
				},
			},
			"number": schema.Int64Attribute{
				Optional:    true,
				Description: openapidocs.NamespaceReadDto_Number + " Finds the Namespace wherever it sits.",
				Validators: []validator.Int64{
					int64validator.ConflictsWith(path.MatchRoot("parent_namespace_id"), path.MatchRoot("stack_id")),
				},
			},
			"parent_namespace_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the Namespace the one looked up sits inside.",
				Validators: []validator.String{
					validators.NotBlank(),
					stringvalidator.ConflictsWith(path.MatchRoot("stack_id")),
				},
			},
			"stack_id": schema.StringAttribute{
				Optional:           true,
				Description:        "Deprecated. Use `parent_namespace_id` with the same value.",
				DeprecationMessage: "Use parent_namespace_id with the same value. A Stack is now a Namespace with no parent.",
				Validators: []validator.String{
					validators.NotBlank(),
				},
			},
		},
	}
}

func (d *namespaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data namespaceMetadataModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	parent := data.ParentNamespaceId
	if parent.IsNull() {
		parent = data.StackId
	}

	var lookup string
	switch {
	case !data.Number.IsNull():
		lookup = fmt.Sprintf("%s/Metadata/ByNumber/%d", namespaceEndpoint, data.Number.ValueInt64())
	case !parent.IsNull():
		lookup = fmt.Sprintf("%s/Metadata/%s/%s", namespaceEndpoint, url.PathEscape(parent.ValueString()), url.PathEscape(data.Name.ValueString()))
	default:
		lookup = fmt.Sprintf("%s/Metadata/Root/%s", namespaceEndpoint, url.PathEscape(data.Name.ValueString()))
	}

	result, httpError := d.client.Get(lookup)
	var err error
	if httpError != nil {
		err = httpError.Error
	} else {
		err = nil
	}

	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Error creating calling GET, unexpected error: "+err.Error())
		return
	}

	err = utils.JsonToPlan(result, &data, []string{"stackid"})

	if err != nil {
		resp.Diagnostics.AddError(namespaceDefaultError, "Failed to convert map to struct: "+err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Name and ID only: a data source exists to resolve an ID, and narrowing it to metadata
// means a principal who may only discover the resource can still use it.
type namespaceMetadataModel struct {
	Name              types.String `tfsdk:"name"`
	Id                types.String `tfsdk:"id"`
	Number            types.Int64  `tfsdk:"number"`
	ParentNamespaceId types.String `tfsdk:"parent_namespace_id"`
	StackId           types.String `tfsdk:"stack_id"`
}
