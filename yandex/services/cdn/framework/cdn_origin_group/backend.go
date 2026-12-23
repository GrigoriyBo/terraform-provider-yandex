package cdn_origin_group

import (
	"context"
	"errors"

	"github.com/yandex-cloud/go-genproto/yandex/cloud/cdn/v1"
	cdnsdk "github.com/yandex-cloud/go-sdk/v2/services/cdn/v1"
	provider_config "github.com/yandex-cloud/terraform-provider-yandex/internal/provider/framework/config"
)

// originGroupBackend isolates the Yandex SDK calls used by the cdn_origin_group
// resource and data source. Mutation methods own the operation polling so the
// resource code does not deal with the SDK's operation machinery; Create
// also unpacks the metadata that carries the freshly-allocated group ID.
//
// ListAll loads every origin group in the folder into memory — the SDK exposes
// a page-aware iterator, but callers want a slice for searching by name.
type originGroupBackend interface {
	Create(ctx context.Context, req *cdn.CreateOriginGroupRequest) (id int64, err error)
	Update(ctx context.Context, req *cdn.UpdateOriginGroupRequest) error
	Delete(ctx context.Context, req *cdn.DeleteOriginGroupRequest) error
	Get(ctx context.Context, req *cdn.GetOriginGroupRequest) (*cdn.OriginGroup, error)
	ListAll(ctx context.Context, req *cdn.ListOriginGroupsRequest) ([]*cdn.OriginGroup, error)
}

type sdkBackend struct {
	cfg *provider_config.Config
}

func newSDKBackend(cfg *provider_config.Config) *sdkBackend {
	return &sdkBackend{cfg: cfg}
}

func (b *sdkBackend) Create(ctx context.Context, req *cdn.CreateOriginGroupRequest) (int64, error) {
	op, err := cdnsdk.NewOriginGroupClient(b.cfg.SDKv2).Create(ctx, req)
	if err != nil {
		return 0, err
	}
	if _, err := op.Wait(ctx); err != nil {
		return 0, err
	}
	meta := op.Metadata()
	if meta == nil {
		return 0, errors.New("operation returned no metadata")
	}
	return meta.OriginGroupId, nil
}

func (b *sdkBackend) Update(ctx context.Context, req *cdn.UpdateOriginGroupRequest) error {
	op, err := cdnsdk.NewOriginGroupClient(b.cfg.SDKv2).Update(ctx, req)
	if err != nil {
		return err
	}
	_, err = op.Wait(ctx)
	return err
}

func (b *sdkBackend) Delete(ctx context.Context, req *cdn.DeleteOriginGroupRequest) error {
	op, err := cdnsdk.NewOriginGroupClient(b.cfg.SDKv2).Delete(ctx, req)
	if err != nil {
		return err
	}
	_, err = op.Wait(ctx)
	return err
}

func (b *sdkBackend) Get(ctx context.Context, req *cdn.GetOriginGroupRequest) (*cdn.OriginGroup, error) {
	return cdnsdk.NewOriginGroupClient(b.cfg.SDKv2).Get(ctx, req)
}

func (b *sdkBackend) ListAll(ctx context.Context, req *cdn.ListOriginGroupsRequest) ([]*cdn.OriginGroup, error) {
	return cdnsdk.NewOriginGroupClient(b.cfg.SDKv2).Iterator(ctx, req).TakeAll()
}
