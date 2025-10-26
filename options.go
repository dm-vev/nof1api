package nof1api

import (
	"net/http"
	"time"
)

const defaultBaseURL = "https://nof1.ai/api"

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (useful for tests).
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithHTTPClient injects a custom HTTP client implementation.
func WithHTTPClient(client HTTPClient) Option {
	return func(c *Client) {
		if client != nil {
			c.httpClient = client
		}
	}
}

func defaultHTTPClient() HTTPClient {
	return &http.Client{
		Timeout: 10 * time.Second,
	}
}
