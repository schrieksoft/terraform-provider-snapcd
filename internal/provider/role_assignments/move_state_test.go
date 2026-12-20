// SPDX-License-Identifier: MPL-2.0

package role_assignments

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func movedRole(t *testing.T, stackRole string) namespaceRoleAssignmentModel {
	ctx := context.Background()

	var source, target resource.SchemaResponse
	StackRoleAssignmentResource().Schema(ctx, resource.SchemaRequest{}, &source)
	NamespaceRoleAssignmentResource().Schema(ctx, resource.SchemaRequest{}, &target)

	sourceState := tfsdk.State{Schema: source.Schema}
	if diags := sourceState.Set(ctx, &stackRoleAssignmentModel{
		Id:                     types.StringValue("a"),
		StackId:                types.StringValue("s"),
		PrincipalId:            types.StringValue("p"),
		PrincipalDiscriminator: types.StringValue("User"),
		RoleName:               types.StringValue(stackRole),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	resp := resource.MoveStateResponse{TargetState: tfsdk.State{Schema: target.Schema}}
	(&namespaceRoleAssignmentResource{}).MoveState(ctx)[0].StateMover(ctx,
		resource.MoveStateRequest{SourceTypeName: "snapcd_stack_role_assignment", SourceState: &sourceState}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	var moved namespaceRoleAssignmentModel
	if diags := resp.TargetState.Get(ctx, &moved); diags.HasError() {
		t.Fatal(diags)
	}
	return moved
}

func TestStackRoleMovesToTheNamespaceRoleOfTheSameName(t *testing.T) {
	moved := movedRole(t, "Contributor")

	if moved.RoleName.ValueString() != "Contributor" || moved.NamespaceId.ValueString() != "s" || moved.Id.ValueString() != "a" {
		t.Fatalf("%+v", moved)
	}
}

func TestStackNamespaceCreatorMovesToNestedNamespaceCreator(t *testing.T) {
	if role := movedRole(t, "NamespaceCreator").RoleName.ValueString(); role != "NestedNamespaceCreator" {
		t.Fatalf("role %s", role)
	}
}
