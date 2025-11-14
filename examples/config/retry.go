package main

import (
	"fmt"
	"log"

	"github.com/youssefsiam38/portkeyai"
)

func main() {
	// Example 1: Basic retry configuration
	fmt.Println("Example 1: Basic retry configuration")

	basicRetryConfig := portkeyai.NewRetryConfig(
		5,                          // 5 retry attempts
		[]int{429, 500, 502, 503}, // Retry on these status codes
	)

	configJSON, err := basicRetryConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Basic Retry Config:")
	fmt.Println(configJSON)
	fmt.Println()

	// Example 2: Aggressive retry for rate limits
	fmt.Println("Example 2: Aggressive retry for rate limits")

	rateLimitConfig := portkeyai.NewConfig().
		WithRetry(10, []int{429}). // Retry up to 10 times for rate limits
		WithRequestTimeout(60000)  // 60 second timeout

	rateLimitJSON, err := rateLimitConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Rate Limit Retry Config:")
	fmt.Println(rateLimitJSON)
	fmt.Println()

	// Example 3: Conservative retry for production
	fmt.Println("Example 3: Conservative retry for production")

	prodConfig := portkeyai.NewConfig().
		WithRetry(3, []int{500, 502, 503, 504}). // Only retry on server errors
		WithRequestTimeout(30000).               // 30 second timeout
		AddVirtualKeyTarget("primary-provider")

	prodJSON, err := prodConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Production Retry Config:")
	fmt.Println(prodJSON)
	fmt.Println()

	// Example 4: No retry for fast-fail scenarios
	fmt.Println("Example 4: No retry (fast-fail)")

	noRetryConfig := portkeyai.NewConfig().
		WithRetry(0, []int{}). // Disable retries
		AddVirtualKeyTarget("fast-provider")

	noRetryJSON, err := noRetryConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("No Retry Config:")
	fmt.Println(noRetryJSON)
	fmt.Println()

	// Example 5: Combined retry with fallback
	fmt.Println("Example 5: Retry + Fallback strategy")

	combinedConfig := portkeyai.NewConfig().
		WithRetry(3, []int{500, 502, 503}). // Global retry
		WithFallbackStrategy().
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("primary-provider").
			WithRetry(5, []int{429, 500}). // More retries for primary
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("backup-provider").
			WithRetry(2, []int{500}). // Fewer retries for backup
			Build())

	combinedJSON, err := combinedConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Combined Retry + Fallback Config:")
	fmt.Println(combinedJSON)
}
