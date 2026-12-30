package automatio

import (
	"context"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

type searchResult struct {
	Rank        int
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

func tableSearch() *plugin.Table {
	return &plugin.Table{
		Name:        "automatio_search",
		Description: "Pages found by a web search.",
		List: &plugin.ListConfig{
			Hydrate: listSearch,
			KeyColumns: []*plugin.KeyColumn{
				{Name: "query", Require: plugin.Required, CacheMatch: "exact"},
				{Name: "country", Require: plugin.Optional, CacheMatch: "exact"},
				{Name: "language", Require: plugin.Optional, CacheMatch: "exact"},
			},
		},
		Columns: []*plugin.Column{
			{Name: "rank", Type: proto.ColumnType_INT, Description: "The position of the page in the results, from 1."},
			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the page."},
			{Name: "url", Type: proto.ColumnType_STRING, Transform: transform.FromField("URL"), Description: "The address of the page."},
			{Name: "description", Type: proto.ColumnType_STRING, Description: "A short preview of the page."},
			{Name: "date", Type: proto.ColumnType_STRING, Description: "The date of the page as the search gives it, if it gives one."},
			{Name: "query", Type: proto.ColumnType_STRING, Transform: transform.FromQual("query"), Description: "What to search for."},
			{Name: "country", Type: proto.ColumnType_STRING, Transform: transform.FromQual("country"), Description: "Two-letter country code to get the results of that country, for example de."},
			{Name: "language", Type: proto.ColumnType_STRING, Transform: transform.FromQual("language"), Description: "Two-letter code of the language of the results, for example en."},
		},
	}
}

func listSearch(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	query := d.EqualsQualString("query")
	if query == "" {
		return nil, nil
	}
	c, err := connect(d)
	if err != nil {
		return nil, err
	}
	results, err := c.search(ctx, query, d.EqualsQualString("country"), d.EqualsQualString("language"))
	if err != nil {
		plugin.Logger(ctx).Error("automatio_search.listSearch", "api_error", err)
		return nil, err
	}
	for _, result := range results {
		d.StreamListItem(ctx, result)
		if d.RowsRemaining(ctx) == 0 {
			break
		}
	}
	return nil, nil
}

func (c *client) search(ctx context.Context, query, country, language string) ([]searchResult, error) {
	body := map[string]string{"query": query}
	if country != "" {
		body["country"] = country
	}
	if language != "" {
		body["language"] = language
	}
	var answer struct {
		Data struct {
			Results []searchResult `json:"results"`
		} `json:"data"`
	}
	if err := c.call(ctx, "POST", "/tools/web_search", body, &answer); err != nil {
		return nil, err
	}
	for i := range answer.Data.Results {
		answer.Data.Results[i].Rank = i + 1
	}
	return answer.Data.Results, nil
}
