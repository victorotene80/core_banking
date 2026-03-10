package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func New(timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

type Request struct {
	BaseURL     string
	Endpoint    string
	Query       map[string]string
	Headers     map[string]string
	Auth        AuthConfig
	Body        any
	ContentType string
}

type GetRequest struct {
	BaseURL  string
	Endpoint string
	Query    map[string]string
	Headers  map[string]string
	Auth     AuthConfig
}

func (c *Client) Get(ctx context.Context, req GetRequest, out any) error {
	fullURL, err := buildURL(req.BaseURL, req.Endpoint, req.Query)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return fmt.Errorf("create GET request: %w", err)
	}

	applyHeaders(httpReq, req.Headers)
	if err := applyAuth(httpReq, req.Auth); err != nil {
		return err
	}

	return c.do(httpReq, out)
}

func (c *Client) Post(ctx context.Context, req Request, out any) error {
	return c.sendWithBody(ctx, http.MethodPost, req, out)
}

func (c *Client) Put(ctx context.Context, req Request, out any) error {
	return c.sendWithBody(ctx, http.MethodPut, req, out)
}

func (c *Client) Patch(ctx context.Context, req Request, out any) error {
	return c.sendWithBody(ctx, http.MethodPatch, req, out)
}

func (c *Client) Delete(ctx context.Context, req GetRequest, out any) error {
	fullURL, err := buildURL(req.BaseURL, req.Endpoint, req.Query)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, fullURL, nil)
	if err != nil {
		return fmt.Errorf("create DELETE request: %w", err)
	}

	applyHeaders(httpReq, req.Headers)
	if err := applyAuth(httpReq, req.Auth); err != nil {
		return err
	}

	return c.do(httpReq, out)
}

func (c *Client) sendWithBody(ctx context.Context, method string, req Request, out any) error {
	fullURL, err := buildURL(req.BaseURL, req.Endpoint, req.Query)
	if err != nil {
		return err
	}

	var bodyReader io.Reader
	if req.Body != nil {
		payload, err := json.Marshal(req.Body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return fmt.Errorf("create %s request: %w", method, err)
	}

	contentType := req.ContentType
	if contentType == "" {
		contentType = "application/json"
	}
	httpReq.Header.Set("Content-Type", contentType)

	applyHeaders(httpReq, req.Headers)
	if err := applyAuth(httpReq, req.Auth); err != nil {
		return err
	}

	return c.do(httpReq, out)
}

func (c *Client) do(req *http.Request, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &HTTPError{
			StatusCode: resp.StatusCode,
			Body:       string(respBytes),
		}
	}

	if len(respBytes) == 0 || out == nil {
		return nil
	}

	if err := json.Unmarshal(respBytes, out); err != nil {
		return fmt.Errorf("unmarshal response body: %w", err)
	}

	return nil
}

func buildURL(baseURL, endpoint string, query map[string]string) (string, error) {
	if strings.TrimSpace(baseURL) == "" {
		return "", fmt.Errorf("baseURL is required")
	}

	baseURL = strings.TrimRight(baseURL, "/")
	if !strings.HasPrefix(endpoint, "/") {
		endpoint = "/" + endpoint
	}

	full := baseURL + endpoint

	parsed, err := url.Parse(full)
	if err != nil {
		return "", fmt.Errorf("parse url: %w", err)
	}

	if len(query) > 0 {
		q := parsed.Query()
		for k, v := range query {
			q.Set(k, v)
		}
		parsed.RawQuery = q.Encode()
	}

	return parsed.String(), nil
}

func applyHeaders(req *http.Request, headers map[string]string) {
	for k, v := range headers {
		req.Header.Set(k, v)
	}
}