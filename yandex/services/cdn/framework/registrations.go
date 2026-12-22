package framework

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/yandex-cloud/terraform-provider-yandex/yandex/services/cdn/framework/cdn_origin_group"
	"github.com/yandex-cloud/terraform-provider-yandex/yandex/services/cdn/framework/cdn_raw_log"
	"github.com/yandex-cloud/terraform-provider-yandex/yandex/services/cdn/framework/cdn_resource"
	"github.com/yandex-cloud/terraform-provider-yandex/yandex/services/cdn/framework/cdn_rule"
)

func Resources() []func() resource.Resource {
	return []func() resource.Resource{
		cdn_origin_group.NewResource,
		cdn_raw_log.NewResource,
		cdn_resource.NewResource,
		cdn_rule.NewResource,
	}
}

func DataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		cdn_origin_group.NewDataSource,
		cdn_raw_log.NewDataSource,
		cdn_resource.NewDataSource,
		cdn_rule.NewDataSource,
	}
}
