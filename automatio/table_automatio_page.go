package automatio

import (
	"context"
	"errors"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

type page struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	FinalURL string `json:"url"`
	Problem  string `json:"-"`
}

func tablePage() *plugin.Table {
	return &plugin.Table{
		Name:        "automatio_page",
		Description: "The main content of a web page.",
		List: &plugin.ListConfig{
			Hydrate:    listPage,
			KeyColumns: []*plugin.KeyColumn{{Name: "url", Require: plugin.Required, CacheMatch: "exact"}},
		},
		Columns: []*plugin.Column{
			{Name: "url", Type: proto.ColumnType_STRING, Transform: transform.FromQual("url"), Description: "The address of the page to read, with https://."},
			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the page."},
			{Name: "content", Type: proto.ColumnType_STRING, Description: "The main content of the page as Markdown."},
			{Name: "final_url", Type: proto.ColumnType_STRING, Transform: transform.FromField("FinalURL").NullIfZero(), Description: "The address the content came from, after redirects."},
			{Name: "problem", Type: proto.ColumnType_STRING, Description: "Why the page could not be read. Null when it was read."},
		},
	}
}

func listPage(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	url := d.EqualsQualString("url")
	if url == "" {
		return nil, nil
	}
	c, err := connect(d)
	if err != nil {
		return nil, err
	}
	found, err := c.readPage(ctx, url)
	if err != nil {
		plugin.Logger(ctx).Error("automatio_page.listPage", "api_error", err, "url", url)
		return nil, err
	}
	d.StreamListItem(ctx, found)
	return nil, nil
}

// One page that cannot be read must not stop a query over many pages, so its reason goes into the row.
// A refused key, missing credits or an outage concern every page and stay an error.
func (c *client) readPage(ctx context.Context, url string) (page, error) {
	var answer struct {
		Data page `json:"data"`
	}
	err := c.call(ctx, "POST", "/tools/web_read_url", map[string]string{"url": url}, &answer)
	var refused *apiError
	if errors.As(err, &refused) && (refused.Status == 400 || refused.Status == 404 || refused.Status == 422 || refused.Status == 500) {
		return page{Problem: refused.Message}, nil
	}
	return answer.Data, err
}
