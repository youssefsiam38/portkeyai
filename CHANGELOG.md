# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2024-01-14

### Added

#### Core Features
- **Chat Completions API**: Full support for OpenAI-compatible chat completions
  - Non-streaming requests
  - Streaming with SSE (Server-Sent Events)
  - Function calling / tool usage
  - Vision / multi-modal support
- **Embeddings API**: Text embedding generation
  - Single and batch embeddings
  - Custom dimensions support
  - Multiple encoding formats (float, base64)

#### Client Features
- **Automatic Retries**: Built-in exponential backoff with jitter
  - Default: 3 retry attempts
  - Configurable retry status codes (429, 500, 502, 503, 504)
  - Exponential backoff with randomized jitter
- **Connection Pooling**: Optimized HTTP client for performance
- **No Default Timeout**: Designed for long-running streaming requests
- **Flexible Configuration**: Functional options pattern for client setup

#### Advanced Routing
- **Fallback Strategy**: Automatic failover to backup providers
- **Load Balancing**: Distribute requests across multiple providers
  - Equal weight distribution
  - Custom weighted distribution
- **Config Builder**: Fluent API for building complex gateway configurations
- **Model Overrides**: Override models per target in routing configs
- **Nested Strategies**: Support for complex routing hierarchies

#### Observability
- **Request Tracing**: Track requests with trace IDs
- **Hierarchical Spans**: Parent-child span relationships
- **Custom Metadata**: Attach arbitrary metadata to requests
- **Span Naming**: Name spans for better organization

#### Caching
- **Cache Namespaces**: Partition cache by custom strings
- **Force Refresh**: Bypass cache and force new API calls

#### Developer Experience
- **Type-Safe Errors**: Custom error types for different failure modes
  - `APIError` for API-level errors
  - `NetworkError` for network failures
  - `ValidationError` for client-side validation
- **Helper Functions**: Convenient constructors for common operations
  - `NewUserMessage()`, `NewSystemMessage()`, etc.
  - `NewChatCompletionRequest()`, `NewEmbeddingRequest()`
  - `NewUserMessageWithImages()` for multi-modal content
- **Streaming Utilities**:
  - `ChatCompletionStream` with `Recv()` iterator pattern
  - `ChatCompletionAccumulator` for collecting stream chunks
  - `StreamToCompletion()` helper for full stream consumption

#### Self-Hosted Gateway Support
- **Provider Authentication**: Direct API key passing for self-hosted deployments
- **Per-Request Overrides**: Change provider/credentials per request
- **Config-Based Routing**: Advanced routing with API keys in config
- **Optional API Key**: Support for self-hosted without Portkey API key

#### Documentation
- Comprehensive README with quick start guide
- Self-hosted deployment guide (SELF_HOSTED.md)
- Contributing guidelines (CONTRIBUTING.md)
- 8 complete example programs:
  - Basic chat completion
  - Streaming chat completion
  - Function calling / tools
  - Basic embeddings
  - Fallback configuration
  - Load balancing
  - Retry strategies
  - Custom headers and tracing

#### Testing & CI/CD
- **Unit Tests**: 36 comprehensive tests covering all core functionality
- **GitHub Actions CI**: Automated testing on multiple Go versions (1.21, 1.22, 1.23)
- **Multi-Platform Builds**: Linux, macOS, Windows support
- **Code Quality**: golangci-lint integration with strict rules
- **Security Scanning**: Gosec security scanner in CI
- **Code Coverage**: Coverage reporting to Codecov

### Technical Details

#### Architecture
- Modular design with separate services (Chat, Embeddings)
- Functional options pattern for configuration
- Interface-based abstractions for extensibility
- Context-first API design for cancellation support

#### Dependencies
- Zero runtime dependencies (stdlib only)
- Clean go.mod with no bloat
- Compatible with Go 1.21+

#### Opinionated Defaults
- 3 retry attempts with exponential backoff
- Retry on 429, 500, 502, 503, 504 status codes
- 1-30 second retry delay range with jitter
- Connection pooling enabled by default
- No timeout (supports long-running streams)

### Notes

This is the initial release of the Portkey AI Go SDK, designed primarily for self-hosted Portkey Gateway deployments. The SDK provides a production-ready, type-safe interface to the Portkey AI Gateway with comprehensive support for chat completions and embeddings.

The SDK follows Go best practices and provides an idiomatic Go experience while maintaining compatibility with the OpenAI API format for easy migration.

[0.1.0]: https://github.com/youssefsiam38/portkeyai/releases/tag/v0.1.0
