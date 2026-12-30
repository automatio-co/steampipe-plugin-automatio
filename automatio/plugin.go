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
		// A join can ask for many pages at once. Users can change this by its name in a .spc file.
		RateLimiters: []*rate_limiter.Definition{
			{Name: "automatio_api", MaxConcurrency: 5},
		},
		TableMap: map[string]*plugin.Table{
			"automatio_page":   tablePage(),
			"automatio_search": tableSearch(),
			"automatio_task":   tableTask(),
		},
	}
}
