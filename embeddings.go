package portkeyai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// EmbeddingsService handles embedding requests.
type EmbeddingsService struct {
	client *Client
}

// Create sends an embeddings request and returns the response.
func (s *EmbeddingsService) Create(ctx context.Context, req EmbeddingRequest, opts *RequestOptions) (*EmbeddingResponse, error) {
	// Validate required fields
	if err := validateEmbeddingRequest(&req); err != nil {
		return nil, err
	}

	resp, err := s.client.doRequest(ctx, http.MethodPost, "/embeddings", req, opts)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &NetworkError{Err: fmt.Errorf("failed to read response body: %w", err)}
	}

	var embResp EmbeddingResponse
	if err := json.Unmarshal(body, &embResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &embResp, nil
}

// validateEmbeddingRequest validates an embedding request.
func validateEmbeddingRequest(req *EmbeddingRequest) error {
	if req.Model == "" {
		return &ValidationError{
			Field:   "Model",
			Message: "model is required",
		}
	}

	if req.Input == nil {
		return &ValidationError{
			Field:   "Input",
			Message: "input is required",
		}
	}

	// Validate input type
	switch v := req.Input.(type) {
	case string:
		if v == "" {
			return &ValidationError{
				Field:   "Input",
				Message: "input cannot be empty",
			}
		}
	case []string:
		if len(v) == 0 {
			return &ValidationError{
				Field:   "Input",
				Message: "input array cannot be empty",
			}
		}
		for i, s := range v {
			if s == "" {
				return &ValidationError{
					Field:   "Input",
					Message: fmt.Sprintf("input[%d] cannot be empty", i),
				}
			}
		}
	case []int:
		if len(v) == 0 {
			return &ValidationError{
				Field:   "Input",
				Message: "input array cannot be empty",
			}
		}
	case [][]int:
		if len(v) == 0 {
			return &ValidationError{
				Field:   "Input",
				Message: "input array cannot be empty",
			}
		}
	default:
		return &ValidationError{
			Field:   "Input",
			Message: "input must be string, []string, []int, or [][]int",
		}
	}

	return nil
}

// Helper functions for building embedding requests

// NewEmbeddingRequest creates a new embedding request with the given model and input.
func NewEmbeddingRequest(model string, input interface{}) EmbeddingRequest {
	return EmbeddingRequest{
		Model: model,
		Input: input,
	}
}

// NewEmbeddingRequestWithOptions creates a new embedding request with additional options.
func NewEmbeddingRequestWithOptions(model string, input interface{}, encodingFormat string, dimensions *int) EmbeddingRequest {
	return EmbeddingRequest{
		Model:          model,
		Input:          input,
		EncodingFormat: encodingFormat,
		Dimensions:     dimensions,
	}
}
