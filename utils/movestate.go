package utils

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// MoveFrom lets a `moved` block carry state of sourceType over to the resource that returns
// this mover. S is the source's model and T the target's.
func MoveFrom[S any, T any](sourceType string, source resource.Resource, convert func(S) T) resource.StateMover {
	var sourceSchema resource.SchemaResponse
	source.Schema(context.Background(), resource.SchemaRequest{}, &sourceSchema)

	return resource.StateMover{
		SourceSchema: &sourceSchema.Schema,
		StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
			if req.SourceTypeName != sourceType || req.SourceState == nil {
				return
			}

			var from S
			resp.Diagnostics.Append(req.SourceState.Get(ctx, &from)...)
			if resp.Diagnostics.HasError() {
				return
			}

			to := convert(from)
			resp.Diagnostics.Append(resp.TargetState.Set(ctx, &to)...)
		},
	}
}
