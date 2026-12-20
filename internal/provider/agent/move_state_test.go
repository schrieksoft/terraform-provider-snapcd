// SPDX-License-Identifier: MPL-2.0

package agent

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestStackSupplyMovesToANamespaceSupplyThatDescendantsInherit(t *testing.T) {
	ctx := context.Background()

	var source, target resource.SchemaResponse
	AgentStackSupplyResource().Schema(ctx, resource.SchemaRequest{}, &source)
	AgentNamespaceSupplyResource().Schema(ctx, resource.SchemaRequest{}, &target)

	sourceState := tfsdk.State{Schema: source.Schema}
	if diags := sourceState.Set(ctx, &agentStackSupplyModel{
		Id: types.StringValue("a"), StackId: types.StringValue("s"), AgentId: types.StringValue("g"),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	resp := resource.MoveStateResponse{TargetState: tfsdk.State{Schema: target.Schema}}
	(&agentNamespaceSupplyResource{}).MoveState(ctx)[0].StateMover(ctx,
		resource.MoveStateRequest{SourceTypeName: "snapcd_agent_stack_supply", SourceState: &sourceState}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	var moved agentNamespaceSupplyModel
	if diags := resp.TargetState.Get(ctx, &moved); diags.HasError() {
		t.Fatal(diags)
	}
	if moved.NamespaceId.ValueString() != "s" || moved.AgentId.ValueString() != "g" || !moved.InheritedByDescendants.ValueBool() {
		t.Fatalf("%+v", moved)
	}
}
