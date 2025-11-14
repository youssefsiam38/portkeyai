package tests

import (
	"testing"

	"github.com/youssefsiam38/portkeyai"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		opts    []portkeyai.ClientOption
		wantErr bool
	}{
		{
			name:    "valid client with API key only",
			apiKey:  "test-api-key",
			opts:    nil,
			wantErr: false,
		},
		{
			name:    "empty API key should fail",
			apiKey:  "",
			opts:    nil,
			wantErr: true,
		},
		{
			name:   "client with virtual key",
			apiKey: "test-api-key",
			opts: []portkeyai.ClientOption{
				portkeyai.WithVirtualKey("test-virtual-key"),
			},
			wantErr: false,
		},
		{
			name:   "client with custom base URL",
			apiKey: "test-api-key",
			opts: []portkeyai.ClientOption{
				portkeyai.WithBaseURL("https://custom.gateway.ai/v1"),
			},
			wantErr: false,
		},
		{
			name:   "client with all options",
			apiKey: "test-api-key",
			opts: []portkeyai.ClientOption{
				portkeyai.WithVirtualKey("test-virtual-key"),
				portkeyai.WithConfig("test-config"),
				portkeyai.WithBaseURL("https://custom.gateway.ai/v1"),
				portkeyai.WithMaxRetries(5),
			},
			wantErr: false,
		},
		{
			name:   "self-hosted client without API key (provider auth)",
			apiKey: "",
			opts: []portkeyai.ClientOption{
				portkeyai.WithBaseURL("http://localhost:8787"),
				portkeyai.WithProvider("openai"),
				portkeyai.WithAuthorization("Bearer sk-test"),
			},
			wantErr: false,
		},
		{
			name:    "no authentication provided should fail",
			apiKey:  "",
			opts:    []portkeyai.ClientOption{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := portkeyai.NewClient(tt.apiKey, tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Error("NewClient() returned nil client")
			}
		})
	}
}

func TestClientSetters(t *testing.T) {
	client, err := portkeyai.NewClient("test-api-key")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	client.SetVirtualKey("new-virtual-key")
	client.SetConfig("new-config")
	client.SetProvider("openai")
	client.SetAuthorization("Bearer test-token")
	client.SetCustomHost("custom.host.ai")

	// If we got here without panicking, the setters work
}
