package couchdb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client represents a CouchDB client wrapper.
type Client struct {
	BaseURL    string
	username   string
	password   string
	httpClient *http.Client
}

// NewClient creates a new CouchDB client instance.
func NewClient(baseURL, username, password string) (*Client, error) {
	// Ensure baseURL does not end with a trailing slash
	baseURL = strings.TrimSuffix(baseURL, "/")
	
	// Validate URL
	_, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	return &Client{
		BaseURL:    baseURL,
		username:   username,
		password:   password,
		httpClient: &http.Client{},
	}, nil
}

// newRequest creates a new HTTP request with common headers and auth.
func (c *Client) newRequest(ctx context.Context, method, path string, body interface{}) (*http.Request, error) {
	u := fmt.Sprintf("%s/%s", c.BaseURL, strings.TrimPrefix(path, "/"))

	var buf io.ReadWriter
	if body != nil {
		buf = new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, u, buf)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")

	if c.username != "" && c.password != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	return req, nil
}

// do executes the HTTP request and decodes the response body into v, if v is not nil.
func (c *Client) do(req *http.Request, v interface{}) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return resp, checkResponseError(resp)
	}

	if v != nil {
		if err := json.NewDecoder(resp.Body).Decode(v); err != nil && err != io.EOF {
			return resp, err
		}
	}

	return resp, nil
}

// ErrorResponse represents a CouchDB error response.
type ErrorResponse struct {
	ErrorName string `json:"error"`
	Reason    string `json:"reason"`
}

func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("couchdb error: %s - %s", e.ErrorName, e.Reason)
}

func checkResponseError(r *http.Response) error {
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var errResp ErrorResponse
		if err := json.NewDecoder(r.Body).Decode(&errResp); err == nil && errResp.ErrorName != "" {
			return &errResp
		}
	}
	return fmt.Errorf("http error: status code %d", r.StatusCode)
}

// Ping checks if the CouchDB server is reachable and active.
func (c *Client) Ping(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodHead, "/", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ping failed, status code: %d", resp.StatusCode)
	}

	return nil
}
