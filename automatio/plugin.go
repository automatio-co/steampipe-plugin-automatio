package automatio

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
	"github.com/turbot/steampipe-plugin-sdk/v6/rate_limiter"
)

// Plugin describes the tables and the connection.
func Plugin(ctx context.Context) *plugin.Plugin {
	return &plugin.Plugin{
		Name:             "steampipe-plugin-automatio",
		DefaultTransform: transform.FromGo().NullIfZero(),
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: configInstance,
		},
		// The API allows 60 calls a minute for a key. This allows 5 at once and then 54 a minute, so at most 59.
		// Users can change it by its name in a .spc file.
		RateLimiters: []*rate_limiter.Definition{
			{Name: "automatio_api", FillRate: 0.9, BucketSize: 5, Scope: []string{"connection"}},
		},
		TableMap: map[string]*plugin.Table{
			"automatio_page":   tablePage(),
			"automatio_search": tableSearch(),
			"automatio_task":   tableTask(),
		},
	}
}
