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
	client, err := portkeyai.NewClient(
		"",
		portkeyai.WithBaseURL(os.Getenv("PORTKEY_GATEWAY_URL")),
		portkeyai.WithProvider("openai"),
		portkeyai.WithAuthorization("Bearer "+os.Getenv("OPENAI_API_KEY")),
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Example 1: Single text embedding
	fmt.Println("Example 1: Single text embedding")
	req1 := portkeyai.NewEmbeddingRequest(
		"text-embedding-ada-002",
		"The quick brown fox jumps over the lazy dog",
	)

	ctx := context.Background()
	resp1, err := client.Embeddings.Create(ctx, req1, nil)
	if err != nil {
		log.Fatalf("Failed to create embedding: %v", err)
	}

	fmt.Printf("Model: %s\n", resp1.Model)
	fmt.Printf("Embedding dimensions: %d\n", len(resp1.Data[0].Embedding))
	fmt.Printf("First 5 values: %v\n", resp1.Data[0].Embedding[:5])
	fmt.Printf("Usage: %d tokens\n\n", resp1.Usage.TotalTokens)

	// Example 2: Batch embeddings
	fmt.Println("Example 2: Batch embeddings")
	texts := []string{
		"Machine learning is a subset of artificial intelligence",
		"Deep learning uses neural networks with multiple layers",
		"Natural language processing enables computers to understand human language",
	}

	req2 := portkeyai.NewEmbeddingRequest("text-embedding-ada-002", texts)
	resp2, err := client.Embeddings.Create(ctx, req2, nil)
	if err != nil {
		log.Fatalf("Failed to create batch embeddings: %v", err)
	}

	fmt.Printf("Created %d embeddings\n", len(resp2.Data))
	for i, emb := range resp2.Data {
		fmt.Printf("  Embedding %d: %d dimensions\n", i+1, len(emb.Embedding))
	}
	fmt.Printf("Total usage: %d tokens\n\n", resp2.Usage.TotalTokens)

	// Example 3: Embedding with custom dimensions (for newer models)
	fmt.Println("Example 3: Embedding with custom dimensions")
	dimensions := 512
	req3 := portkeyai.NewEmbeddingRequestWithOptions(
		"text-embedding-3-small",
		"Reducing dimensions for efficient storage",
		"float",
		&dimensions,
	)

	resp3, err := client.Embeddings.Create(ctx, req3, nil)
	if err != nil {
		log.Fatalf("Failed to create embedding with custom dimensions: %v", err)
	}

	fmt.Printf("Model: %s\n", resp3.Model)
	fmt.Printf("Embedding dimensions: %d (requested: %d)\n",
		len(resp3.Data[0].Embedding), dimensions)
	fmt.Printf("Usage: %d tokens\n", resp3.Usage.TotalTokens)
}
