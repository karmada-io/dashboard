/*
Copyright 2026 The Karmada Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package mcpclient

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// TestMCPClient_ReloadsToolsOnListChanged checks that a tool added on the
// server after the client has cached its tool list shows up in GetTools.
// mcp-go sends notifications/tools/list_changed to every client on AddTool.
func TestMCPClient_ReloadsToolsOnListChanged(t *testing.T) {
	mcpServer := server.NewMCPServer("Test MCP Server", "1.0.0")
	ConfigMCPServer(mcpServer)

	httpServer := httptest.NewUnstartedServer(nil)
	sseServer := server.NewSSEServer(mcpServer, server.WithBaseURL("http://"+httpServer.Listener.Addr().String()))
	httpServer.Config.Handler = sseServer
	httpServer.Start()
	defer httpServer.Close()

	endpoint, err := sseServer.CompleteSseEndpoint()
	if err != nil {
		t.Fatalf("Failed to get SSE endpoint: %v", err)
	}
	client, err := NewMCPClient(NewMCPConfig(
		WithSSEMode(endpoint),
		WithConnectTimeout(10*time.Second),
		WithRequestTimeout(10*time.Second),
	))
	if err != nil {
		t.Fatalf("Failed to create MCP client: %v", err)
	}
	defer client.Close()

	before := len(client.GetTools())
	if before != len(GetTestTools()) {
		t.Fatalf("Expected %d tools before the change, got %d", len(GetTestTools()), before)
	}

	mcpServer.AddTool(mcp.NewTool("test_added_later"), testEchoHandler)

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, tool := range client.GetTools() {
			if tool.Name == "test_added_later" {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("Tool added on the server never showed up in GetTools(), still have %d tools", len(client.GetTools()))
}

func TestMCPClient_HandleNotification(t *testing.T) {
	tests := []struct {
		method    string
		wantReset bool
	}{
		{method: mcp.MethodNotificationToolsListChanged, wantReset: true},
		{method: mcp.MethodNotificationResourcesListChanged, wantReset: false},
		{method: "tools/listChanged", wantReset: false},
	}
	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			client := &MCPClient{
				config:         DefaultMCPConfig(),
				availableTools: []mcp.Tool{{Name: "test-tool"}},
			}

			notification := mcp.JSONRPCNotification{}
			notification.Method = tt.method
			client.handleNotification(notification)

			client.mu.RLock()
			reset := client.availableTools == nil
			client.mu.RUnlock()
			if reset != tt.wantReset {
				t.Errorf("handleNotification(%q) reset tools = %v, want %v", tt.method, reset, tt.wantReset)
			}
		})
	}
}
