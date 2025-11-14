package tests

import (
	"encoding/json"
	"testing"

	"github.com/youssefsiam38/portkeyai"
)

func TestNewConfig(t *testing.T) {
	builder := portkeyai.NewConfig()
	if builder == nil {
		t.Fatal("NewConfig() returned nil")
	}

	config := builder.BuildConfig()
	if config == nil {
		t.Fatal("BuildConfig() returned nil")
	}
}

func TestConfigWithRetry(t *testing.T) {
	builder := portkeyai.NewConfig().
		WithRetry(5, []int{500, 502, 503})

	config := builder.BuildConfig()
	if config.Retry == nil {
		t.Fatal("Expected Retry to be set")
	}
	if config.Retry.Attempts != 5 {
		t.Errorf("Expected 5 retry attempts, got %d", config.Retry.Attempts)
	}
	if len(config.Retry.OnStatusCodes) != 3 {
		t.Errorf("Expected 3 status codes, got %d", len(config.Retry.OnStatusCodes))
	}
}

func TestConfigWithDefaultRetry(t *testing.T) {
	builder := portkeyai.NewConfig().
		WithDefaultRetry()

	config := builder.BuildConfig()
	if config.Retry == nil {
		t.Fatal("Expected Retry to be set")
	}
	if config.Retry.Attempts != 3 {
		t.Errorf("Expected 3 retry attempts, got %d", config.Retry.Attempts)
	}
}

func TestConfigWithStrategies(t *testing.T) {
	tests := []struct {
		name           string
		configFunc     func() *portkeyai.ConfigBuilder
		expectedMode   string
	}{
		{
			name: "fallback strategy",
			configFunc: func() *portkeyai.ConfigBuilder {
				return portkeyai.NewConfig().WithFallbackStrategy()
			},
			expectedMode: "fallback",
		},
		{
			name: "loadbalance strategy",
			configFunc: func() *portkeyai.ConfigBuilder {
				return portkeyai.NewConfig().WithLoadBalanceStrategy()
			},
			expectedMode: "loadbalance",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := tt.configFunc()
			config := builder.BuildConfig()
			if config.Strategy == nil {
				t.Fatal("Expected Strategy to be set")
			}
			if config.Strategy.Mode != tt.expectedMode {
				t.Errorf("Expected mode '%s', got '%s'", tt.expectedMode, config.Strategy.Mode)
			}
		})
	}
}

func TestConfigAddTargets(t *testing.T) {
	builder := portkeyai.NewConfig().
		AddVirtualKeyTarget("key1").
		AddVirtualKeyTarget("key2").
		AddProviderTarget("openai", "sk-xxx")

	config := builder.BuildConfig()
	if len(config.Targets) != 3 {
		t.Errorf("Expected 3 targets, got %d", len(config.Targets))
	}
}

func TestConfigBuild(t *testing.T) {
	builder := portkeyai.NewConfig().
		WithDefaultRetry().
		WithFallbackStrategy().
		AddVirtualKeyTarget("openai-key").
		AddVirtualKeyTarget("anthropic-key")

	jsonStr, err := builder.Build()
	if err != nil {
		t.Fatalf("Build() error: %v", err)
	}

	// Verify it's valid JSON
	var config map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &config); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}

	// Check structure
	if _, ok := config["retry"]; !ok {
		t.Error("Expected 'retry' in config")
	}
	if _, ok := config["strategy"]; !ok {
		t.Error("Expected 'strategy' in config")
	}
	if _, ok := config["targets"]; !ok {
		t.Error("Expected 'targets' in config")
	}
}

func TestNewFallbackConfig(t *testing.T) {
	builder := portkeyai.NewFallbackConfig("key1", "key2", "key3")
	config := builder.BuildConfig()

	if config.Strategy == nil || config.Strategy.Mode != "fallback" {
		t.Error("Expected fallback strategy")
	}
	if len(config.Targets) != 3 {
		t.Errorf("Expected 3 targets, got %d", len(config.Targets))
	}
	if config.Retry == nil {
		t.Error("Expected default retry to be set")
	}
}

func TestNewLoadBalanceConfig(t *testing.T) {
	builder := portkeyai.NewLoadBalanceConfig("key1", "key2")
	config := builder.BuildConfig()

	if config.Strategy == nil || config.Strategy.Mode != "loadbalance" {
		t.Error("Expected loadbalance strategy")
	}
	if len(config.Targets) != 2 {
		t.Errorf("Expected 2 targets, got %d", len(config.Targets))
	}

	// Check weights
	expectedWeight := 0.5
	for _, target := range config.Targets {
		if target.Weight != expectedWeight {
			t.Errorf("Expected weight %f, got %f", expectedWeight, target.Weight)
		}
	}
}

func TestNewLoadBalanceConfigWeighted(t *testing.T) {
	weights := map[string]float64{
		"key1": 0.7,
		"key2": 0.3,
	}
	builder := portkeyai.NewLoadBalanceConfigWeighted(weights)
	config := builder.BuildConfig()

	if len(config.Targets) != 2 {
		t.Errorf("Expected 2 targets, got %d", len(config.Targets))
	}

	// Verify weights are set
	totalWeight := 0.0
	for _, target := range config.Targets {
		totalWeight += target.Weight
	}
	if totalWeight != 1.0 {
		t.Errorf("Expected total weight 1.0, got %f", totalWeight)
	}
}

func TestTargetBuilder(t *testing.T) {
	target := portkeyai.NewTarget().
		WithVirtualKey("test-key").
		WithWeight(0.5).
		WithModelOverride("gpt-4").
		WithRetry(3, []int{500}).
		Build()

	if target.VirtualKey != "test-key" {
		t.Errorf("Expected virtual key 'test-key', got '%s'", target.VirtualKey)
	}
	if target.Weight != 0.5 {
		t.Errorf("Expected weight 0.5, got %f", target.Weight)
	}
	if target.OverrideParams["model"] != "gpt-4" {
		t.Errorf("Expected model override 'gpt-4', got '%v'", target.OverrideParams["model"])
	}
	if target.Retry == nil || target.Retry.Attempts != 3 {
		t.Error("Expected retry configuration")
	}
}

func TestNewMultiProviderFallback(t *testing.T) {
	builder := portkeyai.NewMultiProviderFallback()
	config := builder.BuildConfig()

	if config.Strategy == nil || config.Strategy.Mode != "fallback" {
		t.Error("Expected fallback strategy")
	}
	if len(config.Targets) < 3 {
		t.Errorf("Expected at least 3 targets, got %d", len(config.Targets))
	}
}

func TestNewCostOptimizedLoadBalance(t *testing.T) {
	builder := portkeyai.NewCostOptimizedLoadBalance("cheap-key", "premium-key")
	config := builder.BuildConfig()

	if config.Strategy == nil || config.Strategy.Mode != "loadbalance" {
		t.Error("Expected loadbalance strategy")
	}
	if len(config.Targets) != 2 {
		t.Errorf("Expected 2 targets, got %d", len(config.Targets))
	}

	// Verify 80/20 split
	if config.Targets[0].Weight != 0.8 {
		t.Errorf("Expected first target weight 0.8, got %f", config.Targets[0].Weight)
	}
	if config.Targets[1].Weight != 0.2 {
		t.Errorf("Expected second target weight 0.2, got %f", config.Targets[1].Weight)
	}
}
