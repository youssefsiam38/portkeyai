package portkeyai

import (
	"encoding/json"
)

// Config represents a Portkey gateway configuration for routing, retries, and fallbacks.
type Config struct {
	Retry          *RetryConfig    `json:"retry,omitempty"`
	RequestTimeout int             `json:"request_timeout,omitempty"` // in milliseconds
	Strategy       *StrategyConfig `json:"strategy,omitempty"`
	Targets        []Target        `json:"targets,omitempty"`
}

// RetryConfig configures retry behavior.
type RetryConfig struct {
	Attempts      int   `json:"attempts"`
	OnStatusCodes []int `json:"on_status_codes,omitempty"`
}

// StrategyConfig defines the routing strategy.
type StrategyConfig struct {
	Mode string `json:"mode"` // "fallback" or "loadbalance"
}

// Target represents a routing target (provider configuration).
type Target struct {
	VirtualKey     string                 `json:"virtual_key,omitempty"`
	Provider       string                 `json:"provider,omitempty"`
	APIKey         string                 `json:"api_key,omitempty"`
	OverrideParams map[string]interface{} `json:"override_params,omitempty"`
	Weight         float64                `json:"weight,omitempty"`   // For load balancing (0.0-1.0)
	Strategy       *StrategyConfig        `json:"strategy,omitempty"` // Nested strategy
	Targets        []Target               `json:"targets,omitempty"`  // Nested targets
	Retry          *RetryConfig           `json:"retry,omitempty"`    // Target-specific retry
}

// ConfigBuilder provides a fluent API for building gateway configurations.
type ConfigBuilder struct {
	config *Config
}

// NewConfig creates a new config builder.
func NewConfig() *ConfigBuilder {
	return &ConfigBuilder{
		config: &Config{
			Targets: make([]Target, 0),
		},
	}
}

// WithRetry sets retry configuration.
func (b *ConfigBuilder) WithRetry(attempts int, statusCodes []int) *ConfigBuilder {
	b.config.Retry = &RetryConfig{
		Attempts:      attempts,
		OnStatusCodes: statusCodes,
	}
	return b
}

// WithDefaultRetry sets default retry configuration (3 attempts on 408, 429, 500, 502, 503, 504).
func (b *ConfigBuilder) WithDefaultRetry() *ConfigBuilder {
	const defaultRetryAttempts = 3
	return b.WithRetry(defaultRetryAttempts, []int{408, 429, 500, 502, 503, 504})
}

// WithRequestTimeout sets request timeout in milliseconds.
func (b *ConfigBuilder) WithRequestTimeout(timeoutMs int) *ConfigBuilder {
	b.config.RequestTimeout = timeoutMs
	return b
}

// WithFallbackStrategy sets the routing strategy to fallback.
func (b *ConfigBuilder) WithFallbackStrategy() *ConfigBuilder {
	b.config.Strategy = &StrategyConfig{Mode: "fallback"}
	return b
}

// WithLoadBalanceStrategy sets the routing strategy to load balancing.
func (b *ConfigBuilder) WithLoadBalanceStrategy() *ConfigBuilder {
	b.config.Strategy = &StrategyConfig{Mode: "loadbalance"}
	return b
}

// AddTarget adds a target to the configuration.
func (b *ConfigBuilder) AddTarget(target *Target) *ConfigBuilder {
	b.config.Targets = append(b.config.Targets, *target)
	return b
}

// AddVirtualKeyTarget adds a simple virtual key target.
func (b *ConfigBuilder) AddVirtualKeyTarget(virtualKey string) *ConfigBuilder {
	return b.AddTarget(&Target{VirtualKey: virtualKey})
}

// AddProviderTarget adds a provider target with API key.
func (b *ConfigBuilder) AddProviderTarget(provider, apiKey string) *ConfigBuilder {
	return b.AddTarget(&Target{
		Provider: provider,
		APIKey:   apiKey,
	})
}

// AddWeightedTarget adds a target with weight (for load balancing).
func (b *ConfigBuilder) AddWeightedTarget(virtualKey string, weight float64) *ConfigBuilder {
	return b.AddTarget(&Target{
		VirtualKey: virtualKey,
		Weight:     weight,
	})
}

// Build returns the built configuration as a JSON string.
func (b *ConfigBuilder) Build() (string, error) {
	jsonData, err := json.Marshal(b.config)
	if err != nil {
		return "", err
	}
	return string(jsonData), nil
}

// BuildConfig returns the configuration as a Config struct.
func (b *ConfigBuilder) BuildConfig() *Config {
	return b.config
}

// ToJSON converts the configuration to a JSON string.
func (c *Config) ToJSON() (string, error) {
	jsonData, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return string(jsonData), nil
}

// Opinionated helper functions for common patterns

// NewFallbackConfig creates a fallback configuration with multiple targets.
// The first target is the primary, and subsequent targets are fallbacks.
func NewFallbackConfig(virtualKeys ...string) *ConfigBuilder {
	builder := NewConfig().
		WithFallbackStrategy().
		WithDefaultRetry()

	for _, key := range virtualKeys {
		builder.AddVirtualKeyTarget(key)
	}

	return builder
}

// NewLoadBalanceConfig creates a load balancing configuration with equal weights.
func NewLoadBalanceConfig(virtualKeys ...string) *ConfigBuilder {
	builder := NewConfig().
		WithLoadBalanceStrategy().
		WithDefaultRetry()

	weight := 1.0 / float64(len(virtualKeys))
	for _, key := range virtualKeys {
		builder.AddWeightedTarget(key, weight)
	}

	return builder
}

// NewLoadBalanceConfigWeighted creates a load balancing configuration with custom weights.
// weights should sum to 1.0 for proper distribution.
func NewLoadBalanceConfigWeighted(targets map[string]float64) *ConfigBuilder {
	builder := NewConfig().
		WithLoadBalanceStrategy().
		WithDefaultRetry()

	for virtualKey, weight := range targets {
		builder.AddWeightedTarget(virtualKey, weight)
	}

	return builder
}

// NewRetryConfig creates a simple retry-only configuration.
func NewRetryConfig(attempts int, statusCodes []int) *ConfigBuilder {
	return NewConfig().WithRetry(attempts, statusCodes)
}

// TargetBuilder provides a fluent API for building targets.
type TargetBuilder struct {
	target *Target
}

// NewTarget creates a new target builder.
func NewTarget() *TargetBuilder {
	return &TargetBuilder{
		target: &Target{
			OverrideParams: make(map[string]interface{}),
		},
	}
}

// WithVirtualKey sets the virtual key for the target.
func (b *TargetBuilder) WithVirtualKey(key string) *TargetBuilder {
	b.target.VirtualKey = key
	return b
}

// WithProvider sets the provider for the target.
func (b *TargetBuilder) WithProvider(provider string) *TargetBuilder {
	b.target.Provider = provider
	return b
}

// WithAPIKey sets the API key for the target.
func (b *TargetBuilder) WithAPIKey(apiKey string) *TargetBuilder {
	b.target.APIKey = apiKey
	return b
}

// WithWeight sets the weight for load balancing.
func (b *TargetBuilder) WithWeight(weight float64) *TargetBuilder {
	b.target.Weight = weight
	return b
}

// WithOverrideParam adds an override parameter.
func (b *TargetBuilder) WithOverrideParam(key string, value interface{}) *TargetBuilder {
	b.target.OverrideParams[key] = value
	return b
}

// WithModelOverride sets the model override parameter.
func (b *TargetBuilder) WithModelOverride(model string) *TargetBuilder {
	return b.WithOverrideParam("model", model)
}

// WithRetry sets target-specific retry configuration.
func (b *TargetBuilder) WithRetry(attempts int, statusCodes []int) *TargetBuilder {
	b.target.Retry = &RetryConfig{
		Attempts:      attempts,
		OnStatusCodes: statusCodes,
	}
	return b
}

// Build returns the built target.
func (b *TargetBuilder) Build() *Target {
	return b.target
}

// Advanced configuration examples

// NewMultiProviderFallback creates a fallback configuration with multiple providers.
// This is useful for high availability across different providers.
func NewMultiProviderFallback() *ConfigBuilder {
	return NewConfig().
		WithFallbackStrategy().
		WithDefaultRetry().
		AddTarget(NewTarget().
			WithVirtualKey("openai-key").
			WithModelOverride("gpt-4").
			Build()).
		AddTarget(NewTarget().
			WithVirtualKey("anthropic-key").
			WithModelOverride("claude-3-opus-20240229").
			Build()).
		AddTarget(NewTarget().
			WithVirtualKey("google-key").
			WithModelOverride("gemini-pro").
			Build())
}

// NewCostOptimizedLoadBalance creates a load balance configuration optimized for cost.
// Routes 80% to cheaper model, 20% to premium model.
func NewCostOptimizedLoadBalance(cheapVirtualKey, premiumVirtualKey string) *ConfigBuilder {
	const (
		cheapWeight   = 0.8
		premiumWeight = 0.2
	)
	return NewConfig().
		WithLoadBalanceStrategy().
		WithDefaultRetry().
		AddWeightedTarget(cheapVirtualKey, cheapWeight).
		AddWeightedTarget(premiumVirtualKey, premiumWeight)
}
