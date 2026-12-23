package cdn_origin_group

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/yandex-cloud/go-genproto/yandex/cloud/cdn/v1"
)

// orderOrigins sorts API origins in the order of prior (state or plan). Origins
// that are not in prior go last, by ID. The API returns origins in a random
// order that changes between reads, while "origin" is an ordered list, so
// without this every reordering shows up as a change.
func orderOrigins(origins []*cdn.Origin, prior []OriginModel) []*cdn.Origin {
	position := make(map[string]int, len(prior))
	for i, origin := range prior {
		if _, ok := position[origin.Source.ValueString()]; !ok {
			position[origin.Source.ValueString()] = i
		}
	}
	rank := func(origin *cdn.Origin) int {
		if i, ok := position[origin.Source]; ok {
			return i
		}
		return math.MaxInt
	}

	ordered := slices.Clone(origins)
	slices.SortFunc(ordered, func(a, b *cdn.Origin) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.Id, b.Id))
	})
	return ordered
}

// flattenOrigins converts API Origins to OriginModel list
func flattenOrigins(ctx context.Context, origins []*cdn.Origin, parentGroupID string, diags *diag.Diagnostics) types.List {
	if len(origins) == 0 {
		return types.ListNull(types.ObjectType{
			AttrTypes: map[string]attr.Type{
				"source":          types.StringType,
				"origin_group_id": types.StringType,
				"enabled":         types.BoolType,
				"backup":          types.BoolType,
			},
		})
	}

	originModels := make([]OriginModel, 0, len(origins))
	for _, origin := range origins {
		model := OriginModel{
			Source:        types.StringValue(origin.Source),
			OriginGroupID: types.StringValue(parentGroupID),
			Enabled:       types.BoolValue(origin.Enabled),
			Backup:        types.BoolValue(origin.Backup),
		}
		originModels = append(originModels, model)
	}

	listVal, d := types.ListValueFrom(ctx, types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"source":          types.StringType,
			"origin_group_id": types.StringType,
			"enabled":         types.BoolType,
			"backup":          types.BoolType,
		},
	}, originModels)
	diags.Append(d...)

	tflog.Debug(ctx, "Flattened origins", map[string]interface{}{
		"count": len(originModels),
	})

	return listVal
}

// flattenCDNOriginGroup converts API OriginGroup to CDNOriginGroupModel
func flattenCDNOriginGroup(ctx context.Context, state *CDNOriginGroupModel, originGroup *cdn.OriginGroup, diags *diag.Diagnostics) {
	state.ID = types.StringValue(strconv.FormatInt(originGroup.Id, 10))
	state.FolderID = types.StringValue(originGroup.FolderId)
	state.Name = types.StringValue(originGroup.Name)
	state.ProviderType = types.StringValue(originGroup.ProviderType)
	state.UseNext = types.BoolValue(originGroup.UseNext)

	var prior []OriginModel
	if !state.Origins.IsNull() && !state.Origins.IsUnknown() {
		diags.Append(state.Origins.ElementsAs(ctx, &prior, false)...)
		if diags.HasError() {
			return
		}
	}
	// Use the group ID for all origins
	state.Origins = flattenOrigins(ctx, orderOrigins(originGroup.Origins, prior), state.ID.ValueString(), diags)

	tflog.Debug(ctx, "Flattened CDN origin group", map[string]interface{}{
		"id":   state.ID.ValueString(),
		"name": state.Name.ValueString(),
	})
}
