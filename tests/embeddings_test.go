package tests

import (
	"testing"

	"github.com/youssefsiam38/portkeyai"
)

func TestNewEmbeddingRequest(t *testing.T) {
	tests := []struct {
		name  string
		model string
		input interface{}
	}{
		{
			name:  "string input",
			model: "text-embedding-ada-002",
			input: "Hello, world!",
		},
		{
			name:  "string array input",
			model: "text-embedding-ada-002",
			input: []string{"Hello", "World"},
		},
		{
			name:  "int array input",
			model: "text-embedding-ada-002",
			input: []int{1, 2, 3, 4, 5},
		},
		{
			name:  "2D int array input",
			model: "text-embedding-ada-002",
			input: [][]int{{1, 2, 3}, {4, 5, 6}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := portkeyai.NewEmbeddingRequest(tt.model, tt.input)
			if req.Model != tt.model {
				t.Errorf("Expected model '%s', got '%s'", tt.model, req.Model)
			}
			if req.Input == nil {
				t.Error("Expected input to be set")
			}
		})
	}
}

func TestNewEmbeddingRequestWithOptions(t *testing.T) {
	dimensions := 512
	req := portkeyai.NewEmbeddingRequestWithOptions(
		"text-embedding-3-small",
		"Hello, world!",
		"float",
		&dimensions,
	)

	if req.Model != "text-embedding-3-small" {
		t.Errorf("Expected model 'text-embedding-3-small', got '%s'", req.Model)
	}
	if req.EncodingFormat != "float" {
		t.Errorf("Expected encoding format 'float', got '%s'", req.EncodingFormat)
	}
	if req.Dimensions == nil || *req.Dimensions != 512 {
		t.Errorf("Expected dimensions 512, got %v", req.Dimensions)
	}
}
