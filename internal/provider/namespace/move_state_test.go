// SPDX-License-Identifier: MPL-2.0

package namespace

import (
	"context"
	"testing"

	"terraform-provider-snapcd/internal/provider/stack"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestStackStateMovesToANamespaceWithNoParent(t *testing.T) {
	ctx := context.Background()

	var source, target resource.SchemaResponse
	stack.StackResource().Schema(ctx, resource.SchemaRequest{}, &source)
	NamespaceResource().Schema(ctx, resource.SchemaRequest{}, &target)

	sourceState := tfsdk.State{Schema: source.Schema}
	if diags := sourceState.Set(ctx, &stackState{
		Id:                         types.StringValue("11111111-1111-1111-1111-111111111111"),
		Name:                       types.StringValue("prod"),
		TriggerBehaviourOnModified: types.StringValue("DoNotTrigger"),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	movers := (&namespaceResource{}).MoveState(ctx)
	if len(movers) != 1 {
		t.Fatalf("expected one mover, got %d", len(movers))
	}

	resp := resource.MoveStateResponse{TargetState: tfsdk.State{Schema: target.Schema}}
	movers[0].StateMover(ctx, resource.MoveStateRequest{SourceTypeName: "snapcd_stack", SourceState: &sourceState}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	var moved namespaceModel
	if diags := resp.TargetState.Get(ctx, &moved); diags.HasError() {
		t.Fatal(diags)
	}
	if moved.Id.ValueString() != "11111111-1111-1111-1111-111111111111" || moved.Name.ValueString() != "prod" {
		t.Fatalf("id %v, name %v", moved.Id, moved.Name)
	}
	if !moved.ParentNamespaceId.IsNull() || !moved.StackId.IsNull() {
		t.Fatalf("a parent was set: %v, %v", moved.ParentNamespaceId, moved.StackId)
	}
}

func TestStateOfAnotherTypeIsNotMoved(t *testing.T) {
	ctx := context.Background()

	var target resource.SchemaResponse
	NamespaceResource().Schema(ctx, resource.SchemaRequest{}, &target)

	resp := resource.MoveStateResponse{TargetState: tfsdk.State{Schema: target.Schema}}
	(&namespaceResource{}).MoveState(ctx)[0].StateMover(ctx, resource.MoveStateRequest{SourceTypeName: "snapcd_module"}, &resp)

	if resp.Diagnostics.HasError() || !resp.TargetState.Raw.IsNull() {
		t.Fatalf("state was written for a type that is not a Stack")
	}
}
