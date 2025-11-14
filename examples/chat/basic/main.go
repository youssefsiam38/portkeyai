package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/youssefsiam38/portkeyai"
)

func main() {
	// Create a new Portkey client for self-hosted gateway
	// Point to your self-hosted gateway and provide your LLM provider API key
	client, err := portkeyai.NewClient(
		"", // No Portkey API key needed for self-hosted
		portkeyai.WithBaseURL(os.Getenv("PORTKEY_GATEWAY_URL")), // e.g., http://localhost:8787
		portkeyai.WithProvider("openai"),
		portkeyai.WithAuthorization("Bearer "+os.Getenv("OPENAI_API_KEY")),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Create a chat completion request
	req := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewSystemMessage("You are a helpful assistant."),
		portkeyai.NewUserMessage("What is the capital of France?"),
	)

	// Send the request
	ctx := context.Background()
	resp, err := client.Chat.Create(ctx, req, nil)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}

	// Print the response
	fmt.Printf("Response: %s\n", resp.Choices[0].Message.Content)
	fmt.Printf("Model: %s\n", resp.Model)
	fmt.Printf("Usage: %d prompt tokens, %d completion tokens, %d total tokens\n",
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens,
	)
}
