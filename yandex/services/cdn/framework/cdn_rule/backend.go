package cdn_rule

import (
	"context"
	"errors"

	"github.com/yandex-cloud/go-genproto/yandex/cloud/cdn/v1"
	cdnsdk "github.com/yandex-cloud/go-sdk/v2/services/cdn/v1"
	provider_config "github.com/yandex-cloud/terraform-provider-yandex/internal/provider/framework/config"
)

// ruleBackend isolates the Yandex SDK calls used by the cdn_rule resource and
// data source. Mutation methods own operation polling so the resource code
// stays focused on Terraform-side logic. Create and Update both unpack the
// metadata that carries the rule ID, because the CDN API's Update is a
// "clone with new ID" operation — the returned ruleID is typically different
// from the one in the request and represents the freshly-rebuilt rule. The
// resource is expected to delete the old rule after a renumbering Update.
type ruleBackend interface {
	Create(ctx context.Context, req *cdn.CreateResourceRuleRequest) (ruleID int64, err error)
	Update(ctx context.Context, req *cdn.UpdateResourceRuleRequest) (newRuleID int64, err error)
	Delete(ctx context.Context, req *cdn.DeleteResourceRuleRequest) error
	Get(ctx context.Context, req *cdn.GetResourceRuleRequest) (*cdn.Rule, error)
	List(ctx context.Context, req *cdn.ListResourceRulesRequest) (*cdn.ListResourceRulesResponse, error)
}

type sdkBackend struct {
	cfg *provider_config.Config
}

func newSDKBackend(cfg *provider_config.Config) *sdkBackend {
	return &sdkBackend{cfg: cfg}
}

func (b *sdkBackend) Create(ctx context.Context, req *cdn.CreateResourceRuleRequest) (int64, error) {
	op, err := cdnsdk.NewResourceRulesClient(b.cfg.SDKv2).Create(ctx, req)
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
	return meta.RuleId, nil
}

func (b *sdkBackend) Update(ctx context.Context, req *cdn.UpdateResourceRuleRequest) (int64, error) {
	op, err := cdnsdk.NewResourceRulesClient(b.cfg.SDKv2).Update(ctx, req)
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
	return meta.RuleId, nil
}

func (b *sdkBackend) Delete(ctx context.Context, req *cdn.DeleteResourceRuleRequest) error {
	op, err := cdnsdk.NewResourceRulesClient(b.cfg.SDKv2).Delete(ctx, req)
	if err != nil {
		return err
	}
	_, err = op.Wait(ctx)
	return err
}

func (b *sdkBackend) Get(ctx context.Context, req *cdn.GetResourceRuleRequest) (*cdn.Rule, error) {
	return cdnsdk.NewResourceRulesClient(b.cfg.SDKv2).Get(ctx, req)
}

func (b *sdkBackend) List(ctx context.Context, req *cdn.ListResourceRulesRequest) (*cdn.ListResourceRulesResponse, error) {
	return cdnsdk.NewResourceRulesClient(b.cfg.SDKv2).List(ctx, req)
}
