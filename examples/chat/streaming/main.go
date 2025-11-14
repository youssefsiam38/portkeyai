package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/youssefsiam38/portkeyai"
)

func main() {
	// Create a new Portkey client for self-hosted gateway
	client, err := portkeyai.NewClient(
		"",
		portkeyai.WithBaseURL(os.Getenv("PORTKEY_GATEWAY_URL")),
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
		portkeyai.NewUserMessage("Write a short poem about Go programming."),
	)

	// Create a streaming request
	ctx := context.Background()
	stream, err := client.Chat.CreateStream(ctx, req, nil)
	if err != nil {
		log.Fatalf("Failed to create stream: %v", err)
	}
	defer stream.Close()

	fmt.Println("Streaming response:")
	fmt.Println("---")

	// Read from the stream
	for {
		chunk, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatalf("Stream error: %v", err)
		}

		// Print the content delta
		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			fmt.Print(chunk.Choices[0].Delta.Content)
		}
	}

	fmt.Println("\n---")
	fmt.Println("Stream completed!")
}
