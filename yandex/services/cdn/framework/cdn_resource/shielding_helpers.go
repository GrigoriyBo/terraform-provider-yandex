package cdn_resource

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/cdn/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// getShieldingLocation retrieves the current shielding location for a CDN resource
// Returns nil if shielding is not enabled (NotFound) or the installation does not
// expose ShieldingService at all (Unimplemented, e.g. Yandex Cloud KZ)
func getShieldingLocation(ctx context.Context, resourceID string, be resourceBackend) (*int64, error) {
	resp, err := be.ShieldingGet(ctx, &cdn.GetShieldingDetailsRequest{
		ResourceId: resourceID,
	})

	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				return nil, nil
			case codes.Unimplemented:
				tflog.Warn(ctx, "CDN shielding API is unavailable; treating shielding as disabled", map[string]interface{}{
					"resource_id": resourceID,
				})
				return nil, nil
			}
		}
		return nil, fmt.Errorf("failed to get shielding details: %w", err)
	}

	if resp == nil {
		return nil, nil
	}

	return &resp.LocationId, nil
}

// updateShieldingIfChanged updates shielding configuration if it has changed between plan and state
// This is called from Update method
func updateShieldingIfChanged(ctx context.Context, plan, state *CDNResourceModel, be resourceBackend) error {
	// Check if shielding has changed
	if plan.Shielding.Equal(state.Shielding) {
		return nil
	}

	resourceID := state.ID.ValueString()

	// Case 1: Enable shielding (plan has value, state is null/empty)
	if !plan.Shielding.IsNull() && plan.Shielding.ValueString() != "" {
		locationID, err := strconv.ParseInt(plan.Shielding.ValueString(), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid shielding location ID: %w", err)
		}
		return enableShielding(ctx, resourceID, locationID, be)
	}

	// Case 2: Disable shielding (plan is null/empty, state has value)
	return disableShielding(ctx, resourceID, be)
}

// defaultShieldingPollInterval is the pause between shielding status reads.
const defaultShieldingPollInterval = 3 * time.Second

// isShieldingPending reports whether the API accepted a shielding change but
// could not apply it yet. While a resource version made by a preceding Create or
// Update is being validated, the operation fails with this error, and the change
// still takes effect in the background, usually within a minute. The API has no
// field for this, so the message is matched.
//
// Do not repeat the request: every attempt makes a new resource version, which
// has to be validated again.
func isShieldingPending(err error) bool {
	return status.Code(err) == codes.FailedPrecondition &&
		strings.Contains(err.Error(), "has not passed config validation")
}

// waitForShielding waits until the API reports the wanted shielding location
// (null or empty means disabled). changeErr is the result of the change request:
// nil and "pending" are waited for, any other error is returned at once.
func (r *cdnResourceResource) waitForShielding(ctx context.Context, resourceID string, want types.String, changeErr error) error {
	if changeErr != nil && !isShieldingPending(changeErr) {
		return changeErr
	}

	interval := r.shieldingPollInterval
	if interval == 0 {
		interval = defaultShieldingPollInterval
	}
	for {
		location, err := getShieldingLocation(ctx, resourceID, r.api())
		if err != nil {
			return err
		}
		if flattenShielding(location).ValueString() == want.ValueString() {
			return nil
		}

		tflog.Debug(ctx, "CDN shielding change is not applied yet, waiting", map[string]interface{}{
			"resource_id": resourceID,
		})
		select {
		case <-ctx.Done():
			if changeErr != nil {
				return fmt.Errorf("shielding change was not applied in time: %w", changeErr)
			}
			return fmt.Errorf("shielding change was not applied in time: %w", ctx.Err())
		case <-time.After(interval):
		}
	}
}

// applyShieldingFromPlan applies shielding configuration from plan (used in Create)
func applyShieldingFromPlan(ctx context.Context, plan *CDNResourceModel, be resourceBackend) error {
	if plan.Shielding.IsNull() || plan.Shielding.ValueString() == "" {
		// Shielding not specified in plan - nothing to do
		return nil
	}

	locationID, err := strconv.ParseInt(plan.Shielding.ValueString(), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid shielding location ID: %w", err)
	}

	return enableShielding(ctx, plan.ID.ValueString(), locationID, be)
}

// enableShielding activates shielding for a CDN resource at the specified location
func enableShielding(ctx context.Context, resourceID string, locationID int64, be resourceBackend) error {
	if err := be.ShieldingActivate(ctx, &cdn.ActivateShieldingRequest{
		ResourceId: resourceID,
		LocationId: locationID,
	}); err != nil {
		return fmt.Errorf("failed to activate shielding: %w", err)
	}
	return nil
}

// disableShielding deactivates shielding for a CDN resource
func disableShielding(ctx context.Context, resourceID string, be resourceBackend) error {
	currentShielding, err := getShieldingLocation(ctx, resourceID, be)
	if err != nil {
		return fmt.Errorf("failed to get current shielding status: %w", err)
	}

	// If shielding is already disabled (nil), do nothing
	if currentShielding == nil {
		return nil
	}
	if err := be.ShieldingDeactivate(ctx, &cdn.DeactivateShieldingRequest{
		ResourceId: resourceID,
	}); err != nil {
		return fmt.Errorf("failed to deactivate shielding: %w", err)
	}
	return nil
}

// flattenShielding converts shielding location ID to Terraform string value
func flattenShielding(shielding *int64) types.String {
	if shielding == nil {
		return types.StringNull()
	}
	return types.StringValue(fmt.Sprintf("%d", *shielding))
}
