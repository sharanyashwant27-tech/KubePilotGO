package prometheus

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

type Client struct {
	api v1.API
}

func New(address string) (*Client, error) {
	client, err := api.NewClient(api.Config{Address: address})
	if err != nil {
		return nil, err
	}
	return &Client{api: v1.NewAPI(client)}, nil
}

func (c *Client) Query(ctx context.Context, query string) (model.Value, error) {
	if query == "" {
		return nil, fmt.Errorf("query required")
	}
	result, _, err := c.api.Query(ctx, query, time.Now())
	return result, err
}

func (c *Client) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) (model.Value, error) {
	if query == "" {
		return nil, fmt.Errorf("query required")
	}
	if step <= 0 {
		step = 15 * time.Second
	}
	result, _, err := c.api.QueryRange(ctx, query, v1.Range{Start: start, End: end, Step: step})
	return result, err
}
