package portkeyai

import (
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the default Portkey API endpoint.
	DefaultBaseURL = "https://api.portkey.ai/v1"

	// DefaultMaxRetries is the default number of retry attempts.
	DefaultMaxRetries = 3

	// DefaultRetryDelay is the default initial retry delay.
	DefaultRetryDelay = 1 * time.Second

	// DefaultMaxRetryDelay is the default maximum retry delay.
	DefaultMaxRetryDelay = 30 * time.Second
)

// ClientOptions contains configuration options for the Portkey client.
type ClientOptions struct {
	// APIKey is your Portkey API key (required).
	APIKey string

	// VirtualKey is a Portkey virtual key that references stored provider credentials.
	VirtualKey string

	// Config is a Portkey gateway configuration (JSON string or config ID).
	Config string

	// BaseURL is the base API endpoint (default: https://api.portkey.ai/v1).
	BaseURL string

	// HTTPClient is a custom HTTP client to use for requests.
	HTTPClient *http.Client

	// MaxRetries is the maximum number of retry attempts for failed requests.
	// Set to 0 to disable retries. Default is 3.
	MaxRetries int

	// RetryDelay is the initial delay between retries (uses exponential backoff).
	// Default is 1 second.
	RetryDelay time.Duration

	// MaxRetryDelay is the maximum delay between retries.
	// Default is 30 seconds.
	MaxRetryDelay time.Duration

	// RetryableStatusCodes is a list of HTTP status codes that should trigger retries.
	// Default is [429, 500, 502, 503, 504].
	RetryableStatusCodes []int

	// Provider specifies the LLM provider when using direct authentication.
	Provider string

	// Authorization is the provider's API key when using direct authentication.
	Authorization string

	// CustomHost is a custom provider host.
	CustomHost string

	// DefaultRequestOptions are default options applied to all requests.
	DefaultRequestOptions *RequestOptions
}

// applyDefaults applies default values to unset options.
func (o *ClientOptions) applyDefaults() {
	if o.BaseURL == "" {
		o.BaseURL = DefaultBaseURL
	}

	if o.HTTPClient == nil {
		//nolint:mnd // Standard HTTP transport configuration values
		o.HTTPClient = &http.Client{
			// No timeout by default to support long-running streaming requests
			Timeout: 0,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxConnsPerHost:     10,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		}
	}

	// Apply default retry settings if not specified
	if o.MaxRetries == 0 {
		o.MaxRetries = DefaultMaxRetries
	}

	if o.RetryDelay == 0 {
		o.RetryDelay = DefaultRetryDelay
	}

	if o.MaxRetryDelay == 0 {
		o.MaxRetryDelay = DefaultMaxRetryDelay
	}

	if o.RetryableStatusCodes == nil {
		o.RetryableStatusCodes = []int{
			http.StatusTooManyRequests,     // 429
			http.StatusInternalServerError, // 500
			http.StatusBadGateway,          // 502
			http.StatusServiceUnavailable,  // 503
			http.StatusGatewayTimeout,      // 504
		}
	}
}

// validate checks if the options are valid.
func (o *ClientOptions) validate() error {
	// For self-hosted gateways, API key is optional if provider auth is provided
	// For hosted Portkey, API key is required
	if o.APIKey == "" && o.Provider == "" && o.Authorization == "" {
		return &ValidationError{
			Field:   "Authentication",
			Message: "either APIKey (for hosted Portkey) or Provider+Authorization (for self-hosted) must be provided",
		}
	}

	return nil
}

// ClientOption is a functional option for configuring the client.
type ClientOption func(*ClientOptions)

// WithVirtualKey sets the virtual key for the client.
func WithVirtualKey(key string) ClientOption {
	return func(o *ClientOptions) {
		o.VirtualKey = key
	}
}

// WithConfig sets the gateway configuration for the client.
func WithConfig(config string) ClientOption {
	return func(o *ClientOptions) {
		o.Config = config
	}
}

// WithBaseURL sets a custom base URL for the client.
func WithBaseURL(url string) ClientOption {
	return func(o *ClientOptions) {
		o.BaseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) ClientOption {
	return func(o *ClientOptions) {
		o.HTTPClient = client
	}
}

// WithMaxRetries sets the maximum number of retry attempts.
func WithMaxRetries(maxRetries int) ClientOption {
	return func(o *ClientOptions) {
		o.MaxRetries = maxRetries
	}
}

// WithRetryDelay sets the initial retry delay.
func WithRetryDelay(delay time.Duration) ClientOption {
	return func(o *ClientOptions) {
		o.RetryDelay = delay
	}
}

// WithMaxRetryDelay sets the maximum retry delay.
func WithMaxRetryDelay(delay time.Duration) ClientOption {
	return func(o *ClientOptions) {
		o.MaxRetryDelay = delay
	}
}

// WithRetryableStatusCodes sets custom status codes that trigger retries.
func WithRetryableStatusCodes(codes []int) ClientOption {
	return func(o *ClientOptions) {
		o.RetryableStatusCodes = codes
	}
}

// WithProvider sets the provider for direct authentication.
func WithProvider(provider string) ClientOption {
	return func(o *ClientOptions) {
		o.Provider = provider
	}
}

// WithAuthorization sets the authorization header for direct authentication.
func WithAuthorization(auth string) ClientOption {
	return func(o *ClientOptions) {
		o.Authorization = auth
	}
}

// WithCustomHost sets a custom provider host.
func WithCustomHost(host string) ClientOption {
	return func(o *ClientOptions) {
		o.CustomHost = host
	}
}

// WithDefaultRequestOptions sets default request options for all requests.
func WithDefaultRequestOptions(opts *RequestOptions) ClientOption {
	return func(o *ClientOptions) {
		o.DefaultRequestOptions = opts
	}
}
