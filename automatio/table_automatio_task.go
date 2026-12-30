package automatio

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

const largestPage = 100

type task struct {
	ID           string    `json:"jobId"`
	Title        string    `json:"title"`
	Status       string    `json:"status"`
	Model        string    `json:"model"`
	CreditsSpent float64   `json:"creditsSpent"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func tableTask() *plugin.Table {
	return &plugin.Table{
		Name:        "automatio_task",
		Description: "Tasks given to the agent through the API, and their results.",
		List: &plugin.ListConfig{
			Hydrate: listTask,
			KeyColumns: []*plugin.KeyColumn{
				{Name: "id", Require: plugin.Optional},
				{Name: "created_at", Require: plugin.Optional, Operators: []string{">", ">="}},
			},
		},
		Columns: []*plugin.Column{
			{Name: "id", Type: proto.ColumnType_STRING, Transform: transform.FromField("ID"), Description: "The id of the task."},
			{Name: "title", Type: proto.ColumnType_STRING, Description: "The title of the task."},
			{Name: "status", Type: proto.ColumnType_STRING, Description: "The state of the task: running, awaiting_input, completed, failed or cancelled."},
			{Name: "result", Type: proto.ColumnType_STRING, Hydrate: getTaskResult, Transform: transform.FromValue().NullIfZero(), Description: "The agent's answer. Asking for this column makes one more call per task."},
			{Name: "model", Type: proto.ColumnType_STRING, Description: "The id of the AI model the task ran on."},
			{Name: "credits_spent", Type: proto.ColumnType_DOUBLE, Transform: transform.FromField("CreditsSpent"), Description: "The credits the task has spent."},
			{Name: "created_at", Type: proto.ColumnType_TIMESTAMP, Description: "When the task was started."},
			{Name: "updated_at", Type: proto.ColumnType_TIMESTAMP, Description: "When the task last changed."},
		},
	}
}

func listTask(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	c, err := connect(d)
	if err != nil {
		return nil, err
	}
	size := largestPage
	if limit := d.QueryContext.Limit; limit != nil && *limit > 0 && int(*limit) < size {
		size = int(*limit)
	}
	// The newest tasks come first, so a lower bound on created_at ends the list early.
	var oldest time.Time
	if d.Quals["created_at"] != nil {
		for _, qual := range d.Quals["created_at"].Quals {
			if bound := qual.Value.GetTimestampValue().AsTime(); bound.After(oldest) {
				oldest = bound
			}
		}
	}
	// The API's answer for one task has no title and no dates, so one task is found in the list too.
	// Only that row is passed on, so its result costs one call and not one for every task.
	id := d.EqualsQualString("id")
	if id != "" {
		size = largestPage
	}
	for cursor := ""; ; {
		tasks, next, err := c.tasks(ctx, size, cursor)
		if err != nil {
			plugin.Logger(ctx).Error("automatio_task.listTask", "api_error", err)
			return nil, err
		}
		for _, found := range tasks {
			if found.CreatedAt.Before(oldest) {
				return nil, nil
			}
			if id != "" && found.ID != id {
				continue
			}
			d.StreamListItem(ctx, found)
			if id != "" || d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}
		if next == "" {
			return nil, nil
		}
		cursor = next
	}
}

func getTaskResult(ctx context.Context, d *plugin.QueryData, h *plugin.HydrateData) (interface{}, error) {
	c, err := connect(d)
	if err != nil {
		return nil, err
	}
	return c.taskResult(ctx, h.Item.(task).ID)
}

func (c *client) tasks(ctx context.Context, size int, cursor string) ([]task, string, error) {
	var answer struct {
		Jobs       []task `json:"jobs"`
		NextCursor string `json:"nextCursor"`
	}
	path := fmt.Sprintf("/agent/jobs?limit=%d", size)
	if cursor != "" {
		path += "&cursor=" + url.QueryEscape(cursor)
	}
	err := c.call(ctx, "GET", path, nil, &answer)
	return answer.Jobs, answer.NextCursor, err
}

func (c *client) taskResult(ctx context.Context, id string) (string, error) {
	var answer struct {
		Result string `json:"result"`
	}
	err := c.call(ctx, "GET", "/agent/"+url.PathEscape(id), nil, &answer)
	var refused *apiError
	if errors.As(err, &refused) && refused.Status == http.StatusNotFound {
		return "", nil // removed since the list was read
	}
	return answer.Result, err
}
