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

	// Define a function/tool
	weatherTool := portkeyai.Tool{
		Type: "function",
		Function: portkeyai.Function{
			Name:        "get_current_weather",
			Description: "Get the current weather in a given location",
			Parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"location": map[string]interface{}{
						"type":        "string",
						"description": "The city and state, e.g. San Francisco, CA",
					},
					"unit": map[string]interface{}{
						"type": "string",
						"enum": []string{"celsius", "fahrenheit"},
					},
				},
				"required": []string{"location"},
			},
		},
	}

	// Create a chat completion request with tools
	req := &portkeyai.ChatCompletionRequest{
		Model: "gpt-4",
		Messages: []portkeyai.ChatCompletionMessage{
			portkeyai.NewUserMessage("What's the weather like in San Francisco?"),
		},
		Tools: []portkeyai.Tool{weatherTool},
	}

	// Send the request
	ctx := context.Background()
	resp, err := client.Chat.Create(ctx, req, nil)
	if err != nil {
		log.Fatalf("Failed to create chat completion: %v", err)
	}

	// Check if the model wants to call a function
	choice := resp.Choices[0]
	if len(choice.Message.ToolCalls) > 0 {
		for _, toolCall := range choice.Message.ToolCalls {
			fmt.Printf("Model wants to call function: %s\n", toolCall.Function.Name)
			fmt.Printf("Arguments: %s\n", toolCall.Function.Arguments)

			// In a real application, you would:
			// 1. Execute the function with the provided arguments
			// 2. Send the result back to the model in a follow-up request
			// 3. Get the final response

			// Example of sending tool result back:
			toolResult := `{"temperature": 22, "unit": "celsius", "description": "Sunny"}`

			followUpReq := &portkeyai.ChatCompletionRequest{
				Model: "gpt-4",
				Messages: []portkeyai.ChatCompletionMessage{
					portkeyai.NewUserMessage("What's the weather like in San Francisco?"),
					choice.Message, // Include the assistant's response with tool calls
					portkeyai.NewToolMessage(toolCall.ID, toolResult),
				},
				Tools: []portkeyai.Tool{weatherTool},
			}

			finalResp, err := client.Chat.Create(ctx, followUpReq, nil)
			if err != nil {
				log.Fatalf("Failed to get final response: %v", err)
			}

			fmt.Printf("\nFinal Response: %s\n", finalResp.Choices[0].Message.Content)
		}
	} else {
		fmt.Printf("Response: %s\n", choice.Message.Content)
	}
}
