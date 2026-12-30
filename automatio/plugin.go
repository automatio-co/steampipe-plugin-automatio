package automatio

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

// Plugin describes the tables and the connection.
func Plugin(ctx context.Context) *plugin.Plugin {
	return &plugin.Plugin{
		Name:             "steampipe-plugin-automatio",
		DefaultTransform: transform.FromGo().NullIfZero(),
		DefaultRetryConfig: &plugin.RetryConfig{
			ShouldRetryErrorFunc: shouldRetry,
		},
		ConnectionConfigSchema: &plugin.ConnectionConfigSchema{
			NewInstance: configInstance,
		},
		TableMap: map[string]*plugin.Table{
			"automatio_page":   tablePage(),
			"automatio_search": tableSearch(),
			"automatio_task":   tableTask(),
		},
	}
}
