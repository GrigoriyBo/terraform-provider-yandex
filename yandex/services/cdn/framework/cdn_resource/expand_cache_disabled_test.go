package cdn_resource

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/cdn/v1"
)

// Omitting a cache block makes the API keep (or, for a new resource, turn on)
// caching, so enabled=false must reach the request.
func TestExpandCacheSettings_DisabledIsSent(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	var result cdn.ResourceOptions

	edge, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: GetEdgeCacheSettingsAttrTypes()},
		[]EdgeCacheSettingsModel{{
			Enabled:      types.BoolValue(false),
			CustomValues: types.MapNull(types.Int64Type),
		}})
	require.False(t, d.HasError(), "%v", d)
	expandEdgeCacheSettings(ctx, edge, &result, &diags)

	browser, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: map[string]attr.Type{
		"enabled":    types.BoolType,
		"cache_time": types.Int64Type,
	}},
		[]BrowserCacheSettingsModel{{Enabled: types.BoolValue(false)}})
	require.False(t, d.HasError(), "%v", d)
	expandBrowserCacheSettings(ctx, browser, &result, &diags)

	require.False(t, diags.HasError(), "%v", diags)
	require.NotNil(t, result.EdgeCacheSettings)
	assert.False(t, result.EdgeCacheSettings.Enabled)
	require.NotNil(t, result.BrowserCacheSettings)
	assert.False(t, result.BrowserCacheSettings.Enabled)
}

func TestExpandCacheSettings_OmittedBlockIsNotSent(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	var result cdn.ResourceOptions
	expandEdgeCacheSettings(ctx, types.ListNull(types.ObjectType{AttrTypes: GetEdgeCacheSettingsAttrTypes()}), &result, &diags)
	assert.Nil(t, result.EdgeCacheSettings)
}
