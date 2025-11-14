package main

import (
	"fmt"
	"log"

	"github.com/youssefsiam38/portkeyai"
)

func main() {
	// Example 1: Equal weight load balancing
	fmt.Println("Example 1: Equal weight load balancing")

	equalConfig, err := portkeyai.NewLoadBalanceConfig(
		"provider-1-key",
		"provider-2-key",
		"provider-3-key",
	).Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Equal Weight Load Balance Config (33.33% each):")
	fmt.Println(equalConfig)
	fmt.Println()

	// Example 2: Weighted load balancing (cost optimization)
	fmt.Println("Example 2: Cost-optimized weighted load balancing")

	// Route 70% to cheap provider, 30% to premium provider
	costOptimizedConfig, err := portkeyai.NewLoadBalanceConfigWeighted(map[string]float64{
		"cheap-provider-key":   0.7,
		"premium-provider-key": 0.3,
	}).Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Cost-Optimized Config (70% cheap, 30% premium):")
	fmt.Println(costOptimizedConfig)
	fmt.Println()

	// Example 3: Performance-based load balancing
	fmt.Println("Example 3: Performance-based weighted load balancing")

	// Distribute based on provider performance/capacity
	performanceConfig := portkeyai.NewConfig().
		WithLoadBalanceStrategy().
		WithDefaultRetry().
		AddWeightedTarget("high-capacity-provider", 0.5).   // 50%
		AddWeightedTarget("medium-capacity-provider", 0.3). // 30%
		AddWeightedTarget("backup-provider", 0.2)           // 20%

	perfConfigJSON, err := performanceConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Performance-Based Config:")
	fmt.Println(perfConfigJSON)
	fmt.Println()

	// Example 4: Load balancing with model overrides
	fmt.Println("Example 4: Load balancing across different models")

	modelDistConfig := portkeyai.NewConfig().
		WithLoadBalanceStrategy().
		WithDefaultRetry().
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("openai-key").
			WithModelOverride("gpt-4").
			WithWeight(0.5).
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("anthropic-key").
			WithModelOverride("claude-3-opus-20240229").
			WithWeight(0.3).
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("google-key").
			WithModelOverride("gemini-pro").
			WithWeight(0.2).
			Build())

	modelConfigJSON, err := modelDistConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Model Distribution Config:")
	fmt.Println(modelConfigJSON)
	fmt.Println()

	// Example 5: Geographic load balancing
	fmt.Println("Example 5: Geographic distribution")

	geoConfig := portkeyai.NewConfig().
		WithLoadBalanceStrategy().
		WithDefaultRetry().
		WithRequestTimeout(30000). // 30 seconds
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("us-east-provider").
			WithWeight(0.4).
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("eu-west-provider").
			WithWeight(0.3).
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("asia-pacific-provider").
			WithWeight(0.3).
			Build())

	geoConfigJSON, err := geoConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Geographic Distribution Config:")
	fmt.Println(geoConfigJSON)
}
