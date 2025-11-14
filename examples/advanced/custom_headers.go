package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/youssefsiam38/portkeyai"
)

func main() {
	// Create a Portkey client for self-hosted gateway
	client, err := portkeyai.NewClient(
		"",
		portkeyai.WithBaseURL(os.Getenv("PORTKEY_GATEWAY_URL")),
		portkeyai.WithProvider("openai"),
		portkeyai.WithAuthorization("Bearer "+os.Getenv("OPENAI_API_KEY")),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Example 1: Request with trace ID for observability
	fmt.Println("Example 1: Using Trace IDs")

	req1 := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewUserMessage("What is machine learning?"),
	)

	opts1 := &portkeyai.RequestOptions{
		TraceID: "user-session-12345",
		SpanName: "ml-question",
	}

	ctx := context.Background()
	resp1, err := client.Chat.Create(ctx, req1, opts1)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}

	if content, ok := resp1.Choices[0].Message.Content.(string); ok {
		if len(content) > 100 {
			fmt.Printf("Response with Trace ID: %s...\n", content[:100])
		} else {
			fmt.Printf("Response with Trace ID: %s\n", content)
		}
	}
	fmt.Println()

	// Example 2: Request with metadata
	fmt.Println("Example 2: Adding custom metadata")

	req2 := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewUserMessage("Explain quantum computing"),
	)

	opts2 := &portkeyai.RequestOptions{
		Metadata: map[string]interface{}{
			"user_id":       "user_789",
			"session_id":    "session_456",
			"environment":   "production",
			"feature_flag":  "quantum_qa_v2",
			"cost_center":   "research_team",
		},
	}

	resp2, err := client.Chat.Create(ctx, req2, opts2)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}

	if content, ok := resp2.Choices[0].Message.Content.(string); ok {
		if len(content) > 100 {
			fmt.Printf("Response with metadata: %s...\n", content[:100])
		} else {
			fmt.Printf("Response with metadata: %s\n", content)
		}
	}
	fmt.Println()

	// Example 3: Using cache with custom namespace
	fmt.Println("Example 3: Cache with custom namespace")

	req3 := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewUserMessage("What is 2+2?"), // Simple query that can be cached
	)

	opts3 := &portkeyai.RequestOptions{
		CacheNamespace: "math-questions",
	}

	// First request - will be cached
	resp3a, err := client.Chat.Create(ctx, req3, opts3)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}
	fmt.Printf("First request (cached): %s\n", resp3a.Choices[0].Message.Content)

	// Second request - will use cache
	resp3b, err := client.Chat.Create(ctx, req3, opts3)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}
	fmt.Printf("Second request (from cache): %s\n", resp3b.Choices[0].Message.Content)
	fmt.Println()

	// Example 4: Force cache refresh
	fmt.Println("Example 4: Force cache refresh")

	opts4 := &portkeyai.RequestOptions{
		CacheNamespace:    "math-questions",
		CacheForceRefresh: true, // Bypass cache and refresh
	}

	resp4, err := client.Chat.Create(ctx, req3, opts4)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}
	fmt.Printf("Forced fresh response: %s\n", resp4.Choices[0].Message.Content)
	fmt.Println()

	// Example 5: Hierarchical spans for complex workflows
	fmt.Println("Example 5: Hierarchical tracing with parent/child spans")

	parentTraceID := "workflow-abc-123"

	// Parent request
	reqParent := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewUserMessage("Analyze the sentiment of: 'This is great!'"),
	)

	optsParent := &portkeyai.RequestOptions{
		TraceID:  parentTraceID,
		SpanID:   "sentiment-analysis",
		SpanName: "Parent Sentiment Analysis",
	}

	respParent, err := client.Chat.Create(ctx, reqParent, optsParent)
	if err != nil {
		log.Fatalf("Failed to create parent request: %v", err)
	}
	fmt.Printf("Parent response: %s\n", respParent.Choices[0].Message.Content)

	// Child request 1
	reqChild1 := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewUserMessage("Extract entities from: 'Apple announced new iPhone'"),
	)

	optsChild1 := &portkeyai.RequestOptions{
		TraceID:      parentTraceID,
		SpanID:       "entity-extraction",
		ParentSpanID: "sentiment-analysis", // Link to parent
		SpanName:     "Entity Extraction",
	}

	respChild1, err := client.Chat.Create(ctx, reqChild1, optsChild1)
	if err != nil {
		log.Fatalf("Failed to create child request: %v", err)
	}
	fmt.Printf("Child 1 response: %s\n", respChild1.Choices[0].Message.Content)

	// Child request 2
	reqChild2 := portkeyai.NewChatCompletionRequest(
		"gpt-4",
		portkeyai.NewUserMessage("Classify topic: 'Technology and Innovation'"),
	)

	optsChild2 := &portkeyai.RequestOptions{
		TraceID:      parentTraceID,
		SpanID:       "topic-classification",
		ParentSpanID: "sentiment-analysis", // Link to parent
		SpanName:     "Topic Classification",
	}

	respChild2, err := client.Chat.Create(ctx, reqChild2, optsChild2)
	if err != nil {
		log.Fatalf("Failed to create child request: %v", err)
	}
	fmt.Printf("Child 2 response: %s\n", respChild2.Choices[0].Message.Content)

	fmt.Println("\nAll requests linked under trace:", parentTraceID)
}
