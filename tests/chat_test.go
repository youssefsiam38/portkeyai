package tests

import (
	"testing"

	"github.com/youssefsiam38/portkeyai"
)

func TestNewUserMessage(t *testing.T) {
	msg := portkeyai.NewUserMessage("Hello, world!")
	if msg.Role != "user" {
		t.Errorf("Expected role 'user', got '%s'", msg.Role)
	}
	if msg.Content != "Hello, world!" {
		t.Errorf("Expected content 'Hello, world!', got '%v'", msg.Content)
	}
}

func TestNewSystemMessage(t *testing.T) {
	msg := portkeyai.NewSystemMessage("You are a helpful assistant.")
	if msg.Role != "system" {
		t.Errorf("Expected role 'system', got '%s'", msg.Role)
	}
	if msg.Content != "You are a helpful assistant." {
		t.Errorf("Expected content 'You are a helpful assistant.', got '%v'", msg.Content)
	}
}

func TestNewAssistantMessage(t *testing.T) {
	msg := portkeyai.NewAssistantMessage("I can help you with that.")
	if msg.Role != "assistant" {
		t.Errorf("Expected role 'assistant', got '%s'", msg.Role)
	}
	if msg.Content != "I can help you with that." {
		t.Errorf("Expected content 'I can help you with that.', got '%v'", msg.Content)
	}
}

func TestNewDeveloperMessage(t *testing.T) {
	msg := portkeyai.NewDeveloperMessage("System instructions")
	if msg.Role != "developer" {
		t.Errorf("Expected role 'developer', got '%s'", msg.Role)
	}
	if msg.Content != "System instructions" {
		t.Errorf("Expected content 'System instructions', got '%v'", msg.Content)
	}
}

func TestNewToolMessage(t *testing.T) {
	msg := portkeyai.NewToolMessage("tool-call-123", "Tool result")
	if msg.Role != "tool" {
		t.Errorf("Expected role 'tool', got '%s'", msg.Role)
	}
	if msg.Content != "Tool result" {
		t.Errorf("Expected content 'Tool result', got '%v'", msg.Content)
	}
	if msg.ToolCallID != "tool-call-123" {
		t.Errorf("Expected tool_call_id 'tool-call-123', got '%s'", msg.ToolCallID)
	}
}

func TestNewChatCompletionRequest(t *testing.T) {
	messages := []portkeyai.ChatCompletionMessage{
		portkeyai.NewSystemMessage("You are helpful"),
		portkeyai.NewUserMessage("Hello!"),
	}
	req := portkeyai.NewChatCompletionRequest("gpt-4", messages...)

	if req.Model != "gpt-4" {
		t.Errorf("Expected model 'gpt-4', got '%s'", req.Model)
	}
	if len(req.Messages) != 2 {
		t.Errorf("Expected 2 messages, got %d", len(req.Messages))
	}
}

func TestNewUserMessageWithImages(t *testing.T) {
	msg := portkeyai.NewUserMessageWithImages(
		"What's in these images?",
		"https://example.com/image1.jpg",
		"https://example.com/image2.jpg",
	)

	if msg.Role != "user" {
		t.Errorf("Expected role 'user', got '%s'", msg.Role)
	}

	// Content should be a slice of ContentPart
	parts, ok := msg.Content.([]interface{})
	if !ok {
		t.Errorf("Expected Content to be []interface{}, got %T", msg.Content)
		return
	}

	if len(parts) != 3 { // 1 text + 2 images
		t.Errorf("Expected 3 content parts, got %d", len(parts))
	}
}
