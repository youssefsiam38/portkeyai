package portkeyai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Client is the Portkey API client.
type Client struct {
	apiKey                string
	virtualKey            string
	config                string
	baseURL               string
	httpClient            *http.Client
	maxRetries            int
	retryDelay            int64
	maxRetryDelay         int64
	retryableStatusCodes  []int
	provider              string
	authorization         string
	customHost            string
	defaultRequestOptions *RequestOptions

	// Services
	Chat       *ChatService
	Embeddings *EmbeddingsService
}

// NewClient creates a new Portkey client with the given API key and options.
func NewClient(apiKey string, opts ...ClientOption) (*Client, error) {
	options := &ClientOptions{
		APIKey: apiKey,
	}

	// Apply functional options
	for _, opt := range opts {
		opt(options)
	}

	// Apply defaults
	options.applyDefaults()

	// Validate options
	if err := options.validate(); err != nil {
		return nil, err
	}

	client := &Client{
		apiKey:                options.APIKey,
		virtualKey:            options.VirtualKey,
		config:                options.Config,
		baseURL:               strings.TrimSuffix(options.BaseURL, "/"),
		httpClient:            options.HTTPClient,
		maxRetries:            options.MaxRetries,
		retryDelay:            options.RetryDelay.Milliseconds(),
		maxRetryDelay:         options.MaxRetryDelay.Milliseconds(),
		retryableStatusCodes:  options.RetryableStatusCodes,
		provider:              options.Provider,
		authorization:         options.Authorization,
		customHost:            options.CustomHost,
		defaultRequestOptions: options.DefaultRequestOptions,
	}

	// Initialize services
	client.Chat = &ChatService{client: client}
	client.Embeddings = &EmbeddingsService{client: client}

	return client, nil
}

// doRequest performs an HTTP request with retry logic.
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, opts *RequestOptions) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonData)
	}

	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, &NetworkError{Err: err}
	}

	// Set headers
	c.setHeaders(req, opts)

	// Perform request with retries
	return c.executeWithRetry(ctx, req)
}

// setHeaders sets the required headers for the request.
func (c *Client) setHeaders(req *http.Request, opts *RequestOptions) {
	req.Header.Set("Content-Type", "application/json")

	// Set API key if provided (required for hosted Portkey, optional for self-hosted)
	if c.apiKey != "" {
		req.Header.Set("x-portkey-api-key", c.apiKey)
	}

	// Set virtual key if provided (only for hosted Portkey)
	if c.virtualKey != "" {
		req.Header.Set("x-portkey-virtual-key", c.virtualKey)
	}

	// Set config if provided
	if c.config != "" {
		req.Header.Set("x-portkey-config", c.config)
	}

	// Set provider if provided
	if c.provider != "" {
		req.Header.Set("x-portkey-provider", c.provider)
	}

	// Set authorization if provided
	if c.authorization != "" {
		req.Header.Set("Authorization", c.authorization)
	}

	// Set custom host if provided
	if c.customHost != "" {
		req.Header.Set("x-portkey-custom-host", c.customHost)
	}

	// Apply default request options if present
	if c.defaultRequestOptions != nil {
		c.applyRequestOptions(req, c.defaultRequestOptions)
	}

	// Apply per-request options if provided
	if opts != nil {
		c.applyRequestOptions(req, opts)
	}
}

// applyRequestOptions applies request options to headers.
func (c *Client) applyRequestOptions(req *http.Request, opts *RequestOptions) {
	if opts.TraceID != "" {
		req.Header.Set("x-portkey-trace-id", opts.TraceID)
	}
	if opts.SpanID != "" {
		req.Header.Set("x-portkey-span-id", opts.SpanID)
	}
	if opts.ParentSpanID != "" {
		req.Header.Set("x-portkey-parent-span-id", opts.ParentSpanID)
	}
	if opts.SpanName != "" {
		req.Header.Set("x-portkey-span-name", opts.SpanName)
	}
	if opts.Metadata != nil {
		if metadataJSON, err := json.Marshal(opts.Metadata); err == nil {
			req.Header.Set("x-portkey-metadata", string(metadataJSON))
		}
	}
	if opts.CacheNamespace != "" {
		req.Header.Set("x-portkey-cache-namespace", opts.CacheNamespace)
	}
	if opts.CacheForceRefresh {
		req.Header.Set("x-portkey-cache-force-refresh", "true")
	}
	if opts.Provider != "" {
		req.Header.Set("x-portkey-provider", opts.Provider)
	}
	if opts.Authorization != "" {
		req.Header.Set("Authorization", opts.Authorization)
	}
	if opts.CustomHost != "" {
		req.Header.Set("x-portkey-custom-host", opts.CustomHost)
	}
}

//nolint:gocyclo // Retry logic requires complex control flow for proper error handling
func (c *Client) executeWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		// Clone request for each attempt (body needs to be reset)
		reqClone := req.Clone(ctx)
		if req.Body != nil {
			// Read the original body
			bodyBytes, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, &NetworkError{Err: err}
			}
			req.Body.Close()

			// Reset for next attempt
			req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			reqClone.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		}

		resp, err := c.httpClient.Do(reqClone)
		if err != nil {
			lastErr = &NetworkError{Err: err}
			if attempt < c.maxRetries {
				waitDuration := calculateBackoff(attempt, c.retryDelay, c.maxRetryDelay)
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-waitFor(waitDuration):
					continue
				}
			}
			continue
		}

		// Check if response is successful
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return resp, nil
		}

		// Parse error
		apiErr := parseAPIError(resp)
		lastErr = apiErr

		// Check if we should retry
		shouldRetry := false
		for _, code := range c.retryableStatusCodes {
			if resp.StatusCode == code {
				shouldRetry = true
				break
			}
		}

		if !shouldRetry || attempt >= c.maxRetries {
			return nil, lastErr
		}

		// Wait before retrying
		waitDuration := calculateBackoff(attempt, c.retryDelay, c.maxRetryDelay)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-waitFor(waitDuration):
			continue
		}
	}

	return nil, lastErr
}

// SetVirtualKey updates the client's virtual key.
func (c *Client) SetVirtualKey(key string) {
	c.virtualKey = key
}

// SetConfig updates the client's gateway configuration.
func (c *Client) SetConfig(config string) {
	c.config = config
}

// SetProvider updates the client's provider.
func (c *Client) SetProvider(provider string) {
	c.provider = provider
}

// SetAuthorization updates the client's authorization header.
func (c *Client) SetAuthorization(auth string) {
	c.authorization = auth
}

// SetCustomHost updates the client's custom host.
func (c *Client) SetCustomHost(host string) {
	c.customHost = host
}
