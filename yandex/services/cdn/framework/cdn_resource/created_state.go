package cdn_resource

import (
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// PlannedStateWithoutUnknowns returns the planned values with every unknown one
// replaced by null. It is used to save a just-created object before the steps
// that compute the rest: Terraform rejects unknown values in state, even when
// Create also returns an error.
func PlannedStateWithoutUnknowns(plan tfsdk.Plan) (tftypes.Value, error) {
	return tftypes.Transform(plan.Raw, func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !v.IsKnown() {
			return tftypes.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
}
