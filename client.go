package nof1api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// HTTPClient describes the subset of http.Client used by the SDK.
type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

// Client communicates with the nof1 API.
type Client struct {
	baseURL    string
	httpClient HTTPClient
}

// NewClient constructs a Client with optional configuration overrides.
func NewClient(opts ...Option) *Client {
	client := &Client{
		baseURL:    defaultBaseURL,
		httpClient: defaultHTTPClient(),
	}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

// AccountTotals retrieves account totals using the provided query options.
func (c *Client) AccountTotals(ctx context.Context, opts ...QueryOption) (*Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	query := newQuery(opts...)
	endpoint, err := c.endpoint("/account-totals", query.toValues())
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("nof1api: unexpected status %d: %s", resp.StatusCode, string(body))
	}

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var data Response
	if err := json.Unmarshal(payload, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// LastMarker returns only the latest hourly marker value.
func (c *Client) LastMarker(ctx context.Context) (int, error) {
	resp, err := c.AccountTotals(ctx)
	if err != nil {
		return 0, err
	}
	return resp.LastHourlyMarkerRead, nil
}

// AccountTotalsSince requests totals starting at the specified marker.
func (c *Client) AccountTotalsSince(ctx context.Context, marker int) (*Response, error) {
	return c.AccountTotals(ctx, WithLastMarker(marker))
}

// AccountTotalsByModel fetches totals and extracts a single model entry.
func (c *Client) AccountTotalsByModel(ctx context.Context, modelID string, opts ...QueryOption) (*AccountTotal, error) {
	resp, err := c.AccountTotals(ctx, opts...)
	if err != nil {
		return nil, err
	}

	account, ok := resp.Account(modelID)
	if !ok {
		return nil, ErrModelNotFound
	}

	return &account, nil
}

func (c *Client) endpoint(path string, values url.Values) (string, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	u.Path = joinURLPath(u.Path, path)
	u.RawQuery = values.Encode()
	return u.String(), nil
}

func joinURLPath(basePath, add string) string {
	switch {
	case basePath == "":
		return add
	case add == "":
		return basePath
	case basePath[len(basePath)-1] == '/' && add[0] == '/':
		return basePath + add[1:]
	case basePath[len(basePath)-1] != '/' && add[0] != '/':
		return basePath + "/" + add
	default:
		return basePath + add
	}
}

type query struct {
	lastMarker *int
}

func newQuery(opts ...QueryOption) query {
	q := query{}
	for _, opt := range opts {
		opt(&q)
	}
	return q
}

func (q query) toValues() url.Values {
	values := url.Values{}
	if q.lastMarker != nil {
		values.Set("lastHourlyMarker", strconv.Itoa(*q.lastMarker))
	}
	return values
}

// QueryOption customizes account totals requests.
type QueryOption func(*query)

// WithLastMarker requests data starting at the specified hourly marker.
func WithLastMarker(marker int) QueryOption {
	return func(q *query) {
		q.lastMarker = &marker
	}
}
