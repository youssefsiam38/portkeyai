# Portkey AI Go SDK Examples

This directory contains comprehensive examples demonstrating various use cases of the Portkey AI Go SDK.

## Running Examples

Each example is a standalone program with its own `main()` function. To run an example:

```bash
# Set your environment variables for self-hosted gateway
export PORTKEY_GATEWAY_URL="http://localhost:8787"  # Your self-hosted gateway URL
export OPENAI_API_KEY="sk-..."  # Your LLM provider API key

# Run a specific example
go run examples/chat/basic.go
go run examples/chat/streaming.go
go run examples/embeddings/basic.go
```

### For Portkey Hosted Platform (Optional)

If using Portkey's hosted platform:

```bash
export PORTKEY_API_KEY="your-portkey-api-key"
export PORTKEY_VIRTUAL_KEY="your-virtual-key"
# Don't set PORTKEY_GATEWAY_URL (defaults to https://api.portkey.ai/v1)
```

## Example Categories

### Chat Completions

- **basic.go** - Simple chat completion request
- **streaming.go** - Streaming chat completions with real-time responses
- **with_tools.go** - Function calling / tool usage

### Embeddings

- **basic.go** - Creating text embeddings (single and batch)

### Configuration

- **fallback.go** - Fallback strategies for high availability
- **loadbalance.go** - Load balancing across multiple providers
- **retry.go** - Custom retry configurations

### Advanced

- **custom_headers.go** - Using trace IDs, metadata, caching, and hierarchical tracing

## Notes

- Examples are designed to be run individually, not built together
- Make sure to set your environment variables before running
- Examples use real API calls and will consume credits
- Each example includes detailed comments explaining the functionality

## Self-Hosted Gateway

To use examples with a self-hosted gateway, update the client initialization:

```go
client, err := portkeyai.NewClient(
    os.Getenv("PORTKEY_API_KEY"),
    portkeyai.WithVirtualKey(os.Getenv("PORTKEY_VIRTUAL_KEY")),
    portkeyai.WithBaseURL("https://your-gateway.example.com"),
)
```

## More Information

For complete documentation, see the main [README.md](../README.md) in the root directory.
