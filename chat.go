package portkeyai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ChatService handles chat completion requests.
type ChatService struct {
	client *Client
}

// Create sends a chat completion request and returns the response.
// For streaming requests, use CreateStream instead.
func (s *ChatService) Create(ctx context.Context, req *ChatCompletionRequest, opts *RequestOptions) (*ChatCompletionResponse, error) {
	if req.Stream {
		return nil, &ValidationError{
			Field:   "Stream",
			Message: "use CreateStream() for streaming requests",
		}
	}

	// Validate required fields
	if err := validateChatRequest(req); err != nil {
		return nil, err
	}

	resp, err := s.client.doRequest(ctx, http.MethodPost, "/chat/completions", req, opts)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &NetworkError{Err: fmt.Errorf("failed to read response body: %w", err)}
	}

	var chatResp ChatCompletionResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &chatResp, nil
}

// CreateStream sends a streaming chat completion request and returns a stream.
// The stream must be closed when done.
func (s *ChatService) CreateStream(ctx context.Context, req *ChatCompletionRequest, opts *RequestOptions) (*ChatCompletionStream, error) {
	// Force streaming
	req.Stream = true

	// Validate required fields
	if err := validateChatRequest(req); err != nil {
		return nil, err
	}

	resp, err := s.client.doRequest(ctx, http.MethodPost, "/chat/completions", req, opts)
	if err != nil {
		return nil, err
	}

	// Check content type for SSE
	contentType := resp.Header.Get("Content-Type")
	if contentType != "text/event-stream" && contentType != "text/event-stream; charset=utf-8" {
		defer resp.Body.Close()
		return nil, fmt.Errorf("unexpected content type for streaming: %s", contentType)
	}

	return newChatCompletionStream(ctx, resp), nil
}

// validateChatRequest validates a chat completion request.
func validateChatRequest(req *ChatCompletionRequest) error {
	if req.Model == "" {
		return &ValidationError{
			Field:   "Model",
			Message: "model is required",
		}
	}

	if len(req.Messages) == 0 {
		return &ValidationError{
			Field:   "Messages",
			Message: "at least one message is required",
		}
	}

	return nil
}

// Helper functions for building chat requests

// NewChatCompletionRequest creates a new chat completion request with the given model and messages.
func NewChatCompletionRequest(model string, messages ...ChatCompletionMessage) *ChatCompletionRequest {
	return &ChatCompletionRequest{
		Model:    model,
		Messages: messages,
	}
}

// NewUserMessage creates a new user message.
func NewUserMessage(content string) ChatCompletionMessage {
	return ChatCompletionMessage{
		Role:    "user",
		Content: content,
	}
}

// NewSystemMessage creates a new system message.
func NewSystemMessage(content string) ChatCompletionMessage {
	return ChatCompletionMessage{
		Role:    "system",
		Content: content,
	}
}

// NewAssistantMessage creates a new assistant message.
func NewAssistantMessage(content string) ChatCompletionMessage {
	return ChatCompletionMessage{
		Role:    "assistant",
		Content: content,
	}
}

// NewDeveloperMessage creates a new developer message.
func NewDeveloperMessage(content string) ChatCompletionMessage {
	return ChatCompletionMessage{
		Role:    "developer",
		Content: content,
	}
}

// NewToolMessage creates a new tool message.
func NewToolMessage(toolCallID, content string) ChatCompletionMessage {
	return ChatCompletionMessage{
		Role:       "tool",
		Content:    content,
		ToolCallID: toolCallID,
	}
}

// NewUserMessageWithImages creates a user message with text and images.
func NewUserMessageWithImages(text string, imageURLs ...string) ChatCompletionMessage {
	parts := make([]interface{}, 0, len(imageURLs)+1)

	// Add text part
	parts = append(parts, ContentPart{
		Type: "text",
		Text: text,
	})

	// Add image parts
	for _, url := range imageURLs {
		parts = append(parts, ContentPart{
			Type: "image_url",
			ImageURL: &ImageURL{
				URL:    url,
				Detail: "auto",
			},
		})
	}

	return ChatCompletionMessage{
		Role:    "user",
		Content: parts,
	}
}
