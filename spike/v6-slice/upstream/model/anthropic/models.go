package anthropic

import (
	"context"
	"github.com/micro-community/micro/v3/spike/v6-slice/upstream/model/internal/catalog"
	"strings"
)

// Models queries the provider's model catalog using its configured endpoint.
func (p *Provider) Models(ctx context.Context) ([]string, error) {
	return catalog.List(ctx, strings.TrimRight(p.opts.BaseURL, "/")+"/v1/models", p.opts.APIKey, "anthropic")
}
