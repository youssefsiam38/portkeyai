package portkeyai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

var (
	// ErrStreamClosed is returned when trying to read from a closed stream.
	ErrStreamClosed = errors.New("stream is closed")

	// streamDoneMarker is the marker that indicates the end of a stream.
	streamDoneMarker = []byte("[DONE]")
)

// ChatCompletionStream represents a streaming chat completion response.
type ChatCompletionStream struct {
	ctx          context.Context
	reader       *bufio.Reader
	response     *http.Response
	currentChunk *ChatCompletionChunk
	err          error
	closed       bool
}

// newChatCompletionStream creates a new chat completion stream from an HTTP response.
func newChatCompletionStream(ctx context.Context, resp *http.Response) *ChatCompletionStream {
	return &ChatCompletionStream{
		ctx:      ctx,
		reader:   bufio.NewReader(resp.Body),
		response: resp,
		closed:   false,
	}
}

// Recv receives the next chunk from the stream.
// It returns io.EOF when the stream is finished.
func (s *ChatCompletionStream) Recv() (*ChatCompletionChunk, error) {
	if s.closed {
		return nil, ErrStreamClosed
	}

	// Check if context is canceled
	select {
	case <-s.ctx.Done():
		s.Close()
		return nil, s.ctx.Err()
	default:
	}

	for {
		line, err := s.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				s.Close()
				return nil, io.EOF
			}
			s.err = &NetworkError{Err: err}
			s.Close()
			return nil, s.err
		}

		// Trim whitespace
		line = bytes.TrimSpace(line)

		// Skip empty lines
		if len(line) == 0 {
			continue
		}

		// Check for SSE data field
		if !bytes.HasPrefix(line, []byte("data: ")) {
			// Skip non-data lines (like comments or event types)
			continue
		}

		// Extract data content
		data := bytes.TrimPrefix(line, []byte("data: "))

		// Check for [DONE] marker
		if bytes.Equal(data, streamDoneMarker) {
			s.Close()
			return nil, io.EOF
		}

		// Parse JSON chunk
		var chunk ChatCompletionChunk
		if err := json.Unmarshal(data, &chunk); err != nil {
			// Some providers might send malformed chunks, log and continue
			continue
		}

		s.currentChunk = &chunk
		return &chunk, nil
	}
}

// Current returns the current chunk (the most recently received chunk).
func (s *ChatCompletionStream) Current() *ChatCompletionChunk {
	return s.currentChunk
}

// Err returns any error that occurred during streaming.
func (s *ChatCompletionStream) Err() error {
	return s.err
}

// Close closes the stream and releases resources.
func (s *ChatCompletionStream) Close() error {
	if s.closed {
		return nil
	}

	s.closed = true
	if s.response != nil && s.response.Body != nil {
		return s.response.Body.Close()
	}
	return nil
}

// ChatCompletionAccumulator helps accumulate streaming chunks into complete messages.
type ChatCompletionAccumulator struct {
	chunks       []*ChatCompletionChunk
	content      strings.Builder
	toolCalls    map[int]*ToolCall
	finishReason string
}

// NewChatCompletionAccumulator creates a new accumulator.
func NewChatCompletionAccumulator() *ChatCompletionAccumulator {
	return &ChatCompletionAccumulator{
		chunks:    make([]*ChatCompletionChunk, 0),
		toolCalls: make(map[int]*ToolCall),
	}
}

// AddChunk adds a chunk to the accumulator.
func (a *ChatCompletionAccumulator) AddChunk(chunk *ChatCompletionChunk) {
	if chunk == nil {
		return
	}

	a.chunks = append(a.chunks, chunk)

	// Accumulate content from the first choice
	if len(chunk.Choices) > 0 {
		choice := chunk.Choices[0]

		// Accumulate content
		if choice.Delta.Content != "" {
			a.content.WriteString(choice.Delta.Content)
		}

		// Accumulate tool calls
		for _, tc := range choice.Delta.ToolCalls {
			// For streaming, tool calls might come in parts
			// This is a simplified accumulation - full implementation would need to handle
			// partial function arguments properly
			if existing, ok := a.toolCalls[0]; ok {
				// Append arguments
				existing.Function.Arguments += tc.Function.Arguments
			} else {
				a.toolCalls[0] = &tc
			}
		}

		// Update finish reason
		if choice.FinishReason != nil && *choice.FinishReason != "" {
			a.finishReason = *choice.FinishReason
		}
	}
}

// GetContent returns the accumulated content.
func (a *ChatCompletionAccumulator) GetContent() string {
	return a.content.String()
}

// GetToolCalls returns the accumulated tool calls.
func (a *ChatCompletionAccumulator) GetToolCalls() []ToolCall {
	calls := make([]ToolCall, 0, len(a.toolCalls))
	for _, tc := range a.toolCalls {
		calls = append(calls, *tc)
	}
	return calls
}

// GetFinishReason returns the finish reason.
func (a *ChatCompletionAccumulator) GetFinishReason() string {
	return a.finishReason
}

// IsFinished returns true if the stream has finished.
func (a *ChatCompletionAccumulator) IsFinished() bool {
	return a.finishReason != ""
}

// ToMessage converts the accumulated data into a complete message.
func (a *ChatCompletionAccumulator) ToMessage() ChatCompletionMessage {
	msg := ChatCompletionMessage{
		Role:    "assistant",
		Content: a.content.String(),
	}

	if len(a.toolCalls) > 0 {
		msg.ToolCalls = a.GetToolCalls()
	}

	return msg
}

// Reset resets the accumulator for reuse.
func (a *ChatCompletionAccumulator) Reset() {
	a.chunks = a.chunks[:0]
	a.content.Reset()
	a.toolCalls = make(map[int]*ToolCall)
	a.finishReason = ""
}

// StreamToCompletion is a helper that consumes an entire stream and returns a complete response.
// This is useful when you want to use streaming for performance but ultimately need the full response.
func StreamToCompletion(ctx context.Context, stream *ChatCompletionStream) (*ChatCompletionResponse, error) {
	if stream == nil {
		return nil, fmt.Errorf("stream is nil")
	}
	defer stream.Close()

	acc := NewChatCompletionAccumulator()
	var lastChunk *ChatCompletionChunk

	for {
		chunk, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		acc.AddChunk(chunk)
		lastChunk = chunk
	}

	if lastChunk == nil {
		return nil, fmt.Errorf("no chunks received from stream")
	}

	// Build the response from accumulated data
	response := &ChatCompletionResponse{
		ID:                lastChunk.ID,
		Object:            "chat.completion",
		Created:           lastChunk.Created,
		Model:             lastChunk.Model,
		SystemFingerprint: lastChunk.SystemFingerprint,
		Choices: []ChatCompletionChoice{
			{
				Index:        0,
				Message:      acc.ToMessage(),
				FinishReason: acc.GetFinishReason(),
			},
		},
		Usage: lastChunk.Usage,
	}

	return response, nil
}
