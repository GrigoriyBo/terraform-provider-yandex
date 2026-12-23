package cdn_origin_group

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/cdn/v1"
)

// The API returns the same origins in a different order on every read. State must
// keep the configured order, and origins it does not know must go last.
func TestFlattenCDNOriginGroup_KeepsPriorOrder(t *testing.T) {
	ctx := context.Background()
	origin := func(id int64, source string, backup bool) *cdn.Origin {
		return &cdn.Origin{Id: id, Source: source, Backup: backup, Enabled: true}
	}
	a, b, c := origin(1, "a", false), origin(2, "b", true), origin(3, "c", true)
	added, added2 := origin(4, "added", true), origin(5, "added2", true)

	read := func(state *CDNOriginGroupModel, origins ...*cdn.Origin) []string {
		var diags diag.Diagnostics
		flattenCDNOriginGroup(ctx, state, &cdn.OriginGroup{Id: 1, Origins: origins}, &diags)
		require.False(t, diags.HasError(), "%v", diags)
		var models []OriginModel
		require.False(t, state.Origins.ElementsAs(ctx, &models, false).HasError())
		var sources []string
		for _, m := range models {
			sources = append(sources, m.Source.ValueString())
		}
		return sources
	}

	var state CDNOriginGroupModel
	assert.Equal(t, []string{"a", "b", "c"}, read(&state, c, a, b), "without prior state the order is by ID")

	// Configured order differs from ID order.
	var diags diag.Diagnostics
	state.Origins = flattenOrigins(ctx, []*cdn.Origin{c, a, b}, "1", &diags)
	require.False(t, diags.HasError())
	assert.Equal(t, []string{"c", "a", "b"}, read(&state, a, b, c))
	assert.Equal(t, []string{"c", "a", "b"}, read(&state, b, c, a))
	assert.Equal(t, []string{"c", "b", "added", "added2"}, read(&state, added2, b, added, c), "drift is still visible")

	state.Origins = types.ListUnknown(state.Origins.ElementType(ctx))
	assert.Equal(t, []string{"a", "b"}, read(&state, b, a))
}
