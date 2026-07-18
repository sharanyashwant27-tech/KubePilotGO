package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 15 * time.Second}}
}

func (c *Client) ListAlerts(ctx context.Context) ([]map[string]interface{}, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v2/alerts", nil)
	if err != nil {
		return nil, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		body, _ := io.ReadAll(response.Body)
		return nil, fmt.Errorf("alertmanager status %d: %s", response.StatusCode, body)
	}
	var result []map[string]interface{}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

type SilenceRequest struct {
	Matchers  []map[string]interface{} `json:"matchers"`
	StartsAt  time.Time                `json:"startsAt"`
	EndsAt    time.Time                `json:"endsAt"`
	CreatedBy string                   `json:"createdBy"`
	Comment   string                   `json:"comment"`
}

func (c *Client) CreateSilence(ctx context.Context, silence SilenceRequest) (map[string]interface{}, error) {
	payload, err := json.Marshal(silence)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v2/silences", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	if response.StatusCode >= 300 {
		return nil, fmt.Errorf("alertmanager status %d: %s", response.StatusCode, data)
	}
	var result map[string]interface{}
	return result, json.Unmarshal(data, &result)
}
