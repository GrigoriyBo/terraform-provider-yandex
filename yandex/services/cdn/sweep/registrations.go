package sweep

import (
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const sweepTimeout = 2 * time.Minute

func Register(add func(string, *resource.Sweeper)) {
	registerResourceYandexCdnOriginGroup(add)
	registerResourceYandexCdnResource(add)
}
