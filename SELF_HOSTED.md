# Self-Hosted Portkey Gateway Guide

This SDK is **primarily designed for self-hosted deployments** of the [Portkey AI Gateway](https://github.com/Portkey-AI/gateway).

## Quick Start for Self-Hosted

### 1. Deploy the Gateway

First, deploy your own Portkey Gateway instance:

```bash
# Using Docker
docker run -p 8787:8787 portkeyai/gateway:latest

# Or follow the deployment guide:
# https://github.com/Portkey-AI/gateway
```

### 2. Use the SDK

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/youssefsiam38/portkeyai"
)

func main() {
    // Create client pointing to your self-hosted gateway
    client, err := portkeyai.NewClient(
        "",  // No Portkey API key needed
        portkeyai.WithBaseURL("http://localhost:8787"),
        portkeyai.WithProvider("openai"),
        portkeyai.WithAuthorization("Bearer "+os.Getenv("OPENAI_API_KEY")),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Use it!
    req := portkeyai.NewChatCompletionRequest(
        "gpt-4",
        portkeyai.NewUserMessage("Hello!"),
    )

    resp, err := client.Chat.Create(context.Background(), req, nil)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(resp.Choices[0].Message.Content)
}
```

## Key Differences from Hosted Portkey

| Feature | Self-Hosted | Hosted Platform |
|---------|-------------|-----------------|
| **API Key Management** | You manage your own LLM provider keys | Portkey manages keys (Virtual Keys) |
| **Authentication** | Direct provider auth | Portkey API key + Virtual Key |
| **Infrastructure** | You host the gateway | Portkey hosts everything |
| **Cost** | Only LLM provider costs | LLM + Portkey subscription |
| **Data Privacy** | All data stays with you | Data passes through Portkey |

## Authentication Patterns

### Option 1: Direct Provider Auth (Recommended)

Pass your provider API key with each request:

```go
client, _ := portkeyai.NewClient(
    "",
    portkeyai.WithBaseURL("http://localhost:8787"),
    portkeyai.WithProvider("openai"),
    portkeyai.WithAuthorization("Bearer sk-..."),
)
```

### Option 2: Per-Request Override

Set provider per request:

```go
client, _ := portkeyai.NewClient(
    "",
    portkeyai.WithBaseURL("http://localhost:8787"),
)

opts := &portkeyai.RequestOptions{
    Provider:      "openai",
    Authorization: "Bearer sk-...",
}

resp, _ := client.Chat.Create(ctx, req, opts)
```

### Option 3: Config-Based (Advanced)

For routing strategies (fallback, load balancing):

```go
config := portkeyai.NewConfig().
    WithFallbackStrategy().
    AddTarget(portkeyai.NewTarget().
        WithProvider("openai").
        WithAPIKey(os.Getenv("OPENAI_API_KEY")).
        Build()).
    AddTarget(portkeyai.NewTarget().
        WithProvider("anthropic").
        WithAPIKey(os.Getenv("ANTHROPIC_API_KEY")).
        Build())

configJSON, _ := config.Build()

client, _ := portkeyai.NewClient(
    "",
    portkeyai.WithBaseURL("http://localhost:8787"),
    portkeyai.WithConfig(configJSON),
)
```

## Environment Variables

```bash
# Required for self-hosted
export PORTKEY_GATEWAY_URL="http://localhost:8787"

# Your LLM provider API keys
export OPENAI_API_KEY="sk-..."
export ANTHROPIC_API_KEY="sk-ant-..."
export GOOGLE_API_KEY="..."

# Optional: For hosted Portkey instead
# export PORTKEY_API_KEY="..."
# export PORTKEY_VIRTUAL_KEY="..."
```

## Features Available in Self-Hosted

All core SDK features work with self-hosted:

- ✅ Chat completions (streaming & non-streaming)
- ✅ Embeddings
- ✅ Function calling / Tools
- ✅ Automatic retries with exponential backoff
- ✅ Fallback routing
- ✅ Load balancing
- ✅ Request tracing
- ✅ Custom metadata
- ✅ Caching (if gateway supports it)

## Not Available in Self-Hosted

These are hosted-platform features:

- ❌ Virtual Keys (API key vault)
- ❌ Portkey Dashboard analytics
- ❌ Managed infrastructure
- ❌ Hosted guardrails
- ❌ Budget limits per key

## Gateway Configuration Examples

### Multi-Provider Fallback

```go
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
        Build())
```

### Load Balancing

```go
config := portkeyai.NewConfig().
    WithLoadBalanceStrategy().
    WithDefaultRetry().
    AddTarget(portkeyai.NewTarget().
        WithProvider("openai").
        WithAPIKey(os.Getenv("OPENAI_API_KEY")).
        WithWeight(0.7).  // 70% of requests
        Build()).
    AddTarget(portkeyai.NewTarget().
        WithProvider("openai").
        WithAPIKey(os.Getenv("OPENAI_API_KEY_2")).
        WithWeight(0.3).  // 30% of requests
        Build())
```

## Resources

- [Self-Hosted Gateway Repo](https://github.com/Portkey-AI/gateway)
- [Gateway Documentation](https://portkey.ai/docs/integrations/gateways/self-hosted-gateway)
- [SDK Examples](./examples/)
- [API Reference](https://portkey.ai/docs/api-reference)

## Support

For self-hosted deployment questions:
- [GitHub Issues](https://github.com/Portkey-AI/gateway/issues)
- [Discord Community](https://portkey.ai/community)

For SDK questions:
- [SDK Issues](https://github.com/youssefsiam38/portkeyai/issues)
