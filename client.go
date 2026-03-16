// Package screenshotcenter provides a Go client for the ScreenshotCenter API.
//
// Example usage:
//
//	client := screenshotcenter.New("your_api_key")
//	shot, err := client.Screenshot.Create("https://example.com", nil)
//	if err != nil { log.Fatal(err) }
//	result, err := client.WaitFor(shot.ID, nil)
package screenshotcenter

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.screenshotcenter.com/api/v1"

// Transport is an interface for the HTTP layer — swap in a mock for testing.
type Transport interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client is the ScreenshotCenter API client.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient Transport

	Screenshot *ScreenshotNamespace
	Batch      *BatchNamespace
	Crawl      *CrawlNamespace
	Account    *AccountNamespace
}

// New creates a Client with the default production base URL.
func New(apiKey string) *Client {
	return NewWithOptions(apiKey, defaultBaseURL, &http.Client{Timeout: 30 * time.Second})
}

// NewWithOptions creates a Client with a custom base URL and HTTP transport.
func NewWithOptions(apiKey, baseURL string, transport Transport) *Client {
	c := &Client{
		apiKey:     apiKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: transport,
	}
	c.Screenshot = &ScreenshotNamespace{client: c}
	c.Batch = &BatchNamespace{client: c}
	c.Crawl = &CrawlNamespace{client: c}
	c.Account = &AccountNamespace{client: c}
	return c
}

// WaitFor polls a screenshot until it reaches "finished" or "error".
func (c *Client) WaitFor(id int64, opts *WaitForOptions) (*Screenshot, error) {
	interval := int64(2000)
	timeout := int64(120000)
	if opts != nil {
		if opts.Interval > 0 {
			interval = opts.Interval
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
	}
	deadline := time.Now().Add(time.Duration(timeout) * time.Millisecond)
	for {
		s, err := c.Screenshot.Info(id)
		if err != nil {
			return nil, err
		}
		switch s.Status {
		case "finished":
			return s, nil
		case "error":
			reason := ""
			if s.Error != nil {
				reason = *s.Error
			}
			return nil, &ScreenshotFailedError{ScreenshotID: id, Reason: reason}
		}
		if time.Now().Add(time.Duration(interval) * time.Millisecond).After(deadline) {
			return nil, &TimeoutError{ScreenshotID: id, TimeoutMs: timeout}
		}
		time.Sleep(time.Duration(interval) * time.Millisecond)
	}
}

// ── Internal helpers ──────────────────────────────────────────────────────────

type apiEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
	Code    string          `json:"code"`
	Fields  map[string][]string `json:"fields"`
}

func (c *Client) buildURL(endpoint string, params map[string]string) string {
	q := url.Values{}
	q.Set("key", c.apiKey)
	for k, v := range params {
		q.Set(k, v)
	}
	return c.baseURL + endpoint + "?" + q.Encode()
}

func (c *Client) get(endpoint string, params map[string]string) (json.RawMessage, error) {
	u := c.buildURL(endpoint, params)
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	return c.doRequest(req)
}

func (c *Client) getBytes(endpoint string, params map[string]string) ([]byte, error) {
	u := c.buildURL(endpoint, params)
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.parseError(body, resp.StatusCode)
	}
	return body, nil
}

func (c *Client) post(endpoint string, body io.Reader, contentType string, params map[string]string) (json.RawMessage, error) {
	u := c.buildURL(endpoint, params)
	req, err := http.NewRequest("POST", u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	return c.doRequest(req)
}

func (c *Client) doRequest(req *http.Request) (json.RawMessage, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, c.parseError(body, resp.StatusCode)
	}
	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("screenshotcenter: failed to parse response: %w", err)
	}
	if !env.Success {
		return nil, &ApiError{Message: env.Error, Status: resp.StatusCode, Code: env.Code, Fields: env.Fields}
	}
	return env.Data, nil
}

func (c *Client) parseError(body []byte, status int) error {
	var env apiEnvelope
	if err := json.Unmarshal(body, &env); err == nil && env.Error != "" {
		return &ApiError{Message: env.Error, Status: status, Code: env.Code, Fields: env.Fields}
	}
	return &ApiError{Message: fmt.Sprintf("HTTP %d", status), Status: status}
}

// boolParam converts a bool to a query string value.
func boolParam(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// intParam converts an int to a query string value.
func intParam(v int) string {
	return strconv.Itoa(v)
}
