package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/youssefsiam38/portkeyai"
)

func main() {
	// Example 1: Simple fallback configuration for self-hosted gateway
	fmt.Println("Example 1: Simple fallback with multiple providers")

	// Create a fallback config: try OpenAI first, then Anthropic, then Google
	// For self-hosted, you provide API keys directly in the config
	config := portkeyai.NewConfig().
		WithFallbackStrategy().
		WithDefaultRetry().
		AddTarget(portkeyai.NewTarget().
			WithProvider("openai").
			WithAPIKey(os.Getenv("OPENAI_API_KEY")).
			WithModelOverride("gpt-4").
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithProvider("anthropic").
			WithAPIKey(os.Getenv("ANTHROPIC_API_KEY")).
			WithModelOverride("claude-3-opus-20240229").
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithProvider("google").
			WithAPIKey(os.Getenv("GOOGLE_API_KEY")).
			WithModelOverride("gemini-pro").
			Build())

	configJSON, err := config.Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	fmt.Println("Fallback Config:")
	fmt.Println(configJSON)
	fmt.Println()

	// Create client with fallback configuration
	client, err := portkeyai.NewClient(
		"",
		portkeyai.WithBaseURL(os.Getenv("PORTKEY_GATEWAY_URL")),
		portkeyai.WithConfig(configJSON),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Make a request - it will automatically fallback if the first provider fails
	req := portkeyai.NewChatCompletionRequest(
		"gpt-4", // This will be used with the first available provider
		portkeyai.NewUserMessage("What is 2+2?"),
	)

	ctx := context.Background()
	resp, err := client.Chat.Create(ctx, req, nil)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}

	fmt.Printf("Response: %s\n\n", resp.Choices[0].Message.Content)

	// Example 2: Advanced fallback with model overrides
	fmt.Println("Example 2: Fallback with different models per provider")

	advancedConfig := portkeyai.NewConfig().
		WithFallbackStrategy().
		WithDefaultRetry().
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("openai-key").
			WithModelOverride("gpt-4").
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("anthropic-key").
			WithModelOverride("claude-3-opus-20240229").
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("google-key").
			WithModelOverride("gemini-pro").
			Build())

	configJSON, err := advancedConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build advanced config: %v", err)
	}

	fmt.Println("Advanced Fallback Config:")
	fmt.Println(configJSON)
	fmt.Println()

	// Example 3: Fallback with custom retry per target
	fmt.Println("Example 3: Fallback with target-specific retry settings")

	customRetryConfig := portkeyai.NewConfig().
		WithFallbackStrategy().
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("fast-but-flaky-provider").
			WithRetry(5, []int{500, 502, 503}). // More retries for flaky provider
			Build()).
		AddTarget(portkeyai.NewTarget().
			WithVirtualKey("reliable-provider").
			WithRetry(2, []int{500}). // Fewer retries for reliable provider
			Build())

	customConfigJSON, err := customRetryConfig.Build()
	if err != nil {
		log.Fatalf("Failed to build custom retry config: %v", err)
	}

	fmt.Println("Custom Retry Config:")
	fmt.Println(customConfigJSON)
}
