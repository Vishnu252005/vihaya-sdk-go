package vihaya

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is the main Vihaya API client. Construct one with [NewClient] and
// reuse it across goroutines — it is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	userAgent  string
	headers    map[string]string

	// Events exposes the event-related API methods.
	Events *EventsService

	// Payments exposes the payment-related API methods.
	Payments *PaymentsService
}

// Option configures a [Client] at construction time. See [WithBaseURL],
// [WithHTTPClient], [WithHeader], and [WithUserAgent].
type Option func(*Client)

// WithBaseURL overrides the default API base URL (https://events.vihaya.app).
// Useful for pointing at a staging server or a local mock.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithHTTPClient replaces the default *http.Client. Use this to set custom
// timeouts, transports, or proxies.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithHeader adds a header that will be sent with every request. Call
// multiple times to add multiple headers.
func WithHeader(name, value string) Option {
	return func(c *Client) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[name] = value
	}
}

// WithUserAgent overrides the default User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		c.userAgent = userAgent
	}
}

// NewClient constructs a new Vihaya client with the given API key.
//
// The API key is required; an empty key returns an error. By default the
// client talks to https://events.vihaya.app with a 30-second HTTP timeout.
// Pass [Option] values to override.
//
//	client, err := vihaya.NewClient("vh_live_...",
//	    vihaya.WithBaseURL("https://staging.vihaya.app"),
//	    vihaya.WithHeader("X-Trace-Id", "abc123"),
//	)
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("vihaya: api key is required")
	}

	c := &Client{
		apiKey:  apiKey,
		baseURL: DefaultBaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		userAgent: fmt.Sprintf("vihaya-go/%s", Version),
	}

	for _, opt := range opts {
		opt(c)
	}

	c.Events = &EventsService{client: c}
	c.Payments = &PaymentsService{client: c}

	return c, nil
}

// do performs an HTTP request and decodes the JSON response into out.
// Non-2xx responses are returned as *Error. Callers may pass nil for out
// when they do not care about the response body.
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return &Error{Message: fmt.Sprintf("marshal request body: %v", err)}
		}
		reqBody = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return &Error{Message: fmt.Sprintf("build request: %v", err)}
	}

	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &Error{Message: fmt.Sprintf("network error: %v", err)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Error{Message: fmt.Sprintf("read response body: %v", err), Status: resp.StatusCode}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return buildAPIError(resp.StatusCode, respBody)
	}

	if out == nil || len(respBody) == 0 {
		return nil
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		return &Error{
			Message: fmt.Sprintf("decode response body: %v", err),
			Status:  resp.StatusCode,
			Body:    respBody,
		}
	}

	return nil
}

// buildAPIError extracts a human-readable message from a non-2xx response
// and wraps it in *Error. When the body is not JSON or lacks an "error"
// field, it falls back to a generic HTTP status message.
func buildAPIError(status int, body []byte) error {
	msg := fmt.Sprintf("API error (%d)", status)
	if len(body) > 0 {
		var decoded struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		if json.Unmarshal(body, &decoded) == nil {
			switch {
			case decoded.Error != "":
				msg = decoded.Error
			case decoded.Message != "":
				msg = decoded.Message
			}
		}
	}
	return &Error{Message: msg, Status: status, Body: body}
}
