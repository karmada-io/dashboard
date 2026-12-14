/*
Copyright 2025 The Karmada Authors.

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
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/sashabaranov/go-openai"
	"k8s.io/klog/v2"
)

// MCPClient manages the lifecycle and communication with an MCP server.
type MCPClient struct {
	client             *client.Client
	config             *MCPConfig
	serverInfo         *mcp.InitializeResult
	availableTools     []mcp.Tool
	availableResources []mcp.Resource
	ctx                context.Context
	cancel             context.CancelFunc
	mu                 sync.RWMutex
	closed             bool
}

// NewMCPClient will create a new MCP client with the given configuration.
func NewMCPClient(cfg *MCPConfig) (*MCPClient, error) {
	mcpClient := &MCPClient{
		config: cfg,
	}
	if err := mcpClient.initialize(); err != nil {
		mcpClient.Close()
		return nil, err
	}

	return mcpClient, nil
}

// NewMCPClientWithOptions will create a new MCP client with the given configuration.
func NewMCPClientWithOptions(opts ...MCPConfigOption) (*MCPClient, error) {
	cfg := DefaultMCPConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	mcpClient := &MCPClient{
		config: cfg,
	}
	if err := mcpClient.initialize(); err != nil {
		mcpClient.Close()
		return nil, err
	}

	return mcpClient, nil
}

// initialize sets up the MCP client based on the transport mode
func (c *MCPClient) initialize() error {
	var err error

	switch c.config.TransportMode {
	case TransportModeStdio:
		err = c.initializeStdioClient()
	case TransportModeSSE:
		err = c.initializeSSEClient()
	default:
		return fmt.Errorf("unsupported transport mode: %s", c.config.TransportMode)
	}

	if err != nil {
		return fmt.Errorf("failed to initialize MCP client: %w", err)
	}

	klog.Infof("MCP client initialized successfully")
	return nil
}

// initializeStdioClient sets up stdio transport
func (c *MCPClient) initializeStdioClient() error {
	klog.Infof("Initializing MCP stdio client with server: %s", c.config.ServerPath)

	// Create a long-lived context for the client's lifecycle
	c.ctx, c.cancel = context.WithCancel(context.Background())

	// Create stdio transport with proper environment and args
	stdioTransport := transport.NewStdio(
		c.config.ServerPath,
		nil,
		c.config.StdioArguments...,
	)

	// Create client with the transport
	mcpClient := client.NewClient(stdioTransport)
	mcpClient.OnNotification(c.handleNotification)

	// Start the client with the long-lived context
	if err := mcpClient.Start(c.ctx); err != nil {
		c.cancel()
		klog.Errorf("Failed to start MCP client: %v", err)
		return fmt.Errorf("failed to start MCP client: %w", err)
	}

	c.client = mcpClient
	klog.Infof("MCP stdio client started successfully")

	// Initialize the client with a separate, short-lived context for the handshake
	initCtx, initCancel := context.WithTimeout(context.Background(), c.config.ConnectTimeout)
	defer initCancel()

	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    McpClientName,
		Version: McpClientVersion,
	}
	initRequest.Params.Capabilities = mcp.ClientCapabilities{}

	serverInfo, err := c.client.Initialize(initCtx, initRequest)
	if err != nil {
		c.cancel() // Cancel the main context if handshake fails
		klog.Errorf("Failed to initialize MCP client handshake: %v", err)
		return fmt.Errorf("failed to initialize MCP client: %w", err)
	}

	// Store server info for later use
	c.serverInfo = serverInfo

	klog.Infof("Connected to MCP server: %s (version %s)",
		serverInfo.ServerInfo.Name, serverInfo.ServerInfo.Version)

	klog.Infof("MCP stdio client connection established successfully")
	return nil
}

// initializeSSEClient sets up SSE transport
func (c *MCPClient) initializeSSEClient() error {
	klog.Infof("Initializing MCP SSE client with endpoint: %s", c.config.SSEEndpoint)

	// Create SSE client using the dedicated constructor
	mcpClient, err := client.NewSSEMCPClient(c.config.SSEEndpoint)
	if err != nil {
		return fmt.Errorf("failed to create SSE MCP client: %w", err)
	}

	mcpClient.OnNotification(c.handleNotification)

	// Use a background context for the long-running client connection
	c.ctx, c.cancel = context.WithCancel(context.Background())

	klog.Infof("Starting MCP SSE client connection...")
	if err := mcpClient.Start(c.ctx); err != nil {
		c.cancel() // Cancel the client's main context if start fails
		return fmt.Errorf("failed to start MCP client: %w", err)
	}

	c.client = mcpClient
	klog.Infof("MCP SSE client started successfully")

	// Initialize the client with a separate, short-lived context for the handshake
	klog.Infof("Initializing MCP handshake...")
	initCtx, initCancel := context.WithTimeout(context.Background(), c.config.ConnectTimeout)
	defer initCancel()

	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    McpClientName,
		Version: McpClientVersion,
	}
	initRequest.Params.Capabilities = mcp.ClientCapabilities{}

	serverInfo, err := c.client.Initialize(initCtx, initRequest)
	if err != nil {
		klog.Errorf("MCP handshake failed: %v", err)
		// Don't cancel the main context, just return the error
		return fmt.Errorf("failed to initialize MCP client: %w", err)
	}

	// Store server capabilities for later use
	c.serverInfo = serverInfo

	klog.Infof("Connected to MCP server: %s (version %s)",
		serverInfo.ServerInfo.Name, serverInfo.ServerInfo.Version)

	klog.Infof("MCP SSE client connection established successfully")
	return nil
}

// handleNotification reloads the tools when the server reports that its tool list changed.
func (c *MCPClient) handleNotification(notification mcp.JSONRPCNotification) {
	klog.Infof("Received notification: %s", notification.Method)
	if notification.Method == mcp.MethodNotificationToolsListChanged {
		c.ResetToolsState()
		go c.loadToolsOnDemand()
	}
}

// loadToolsOnDemand attempts to load tools if they haven't been loaded yet
func (c *MCPClient) loadToolsOnDemand() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadToolsWithoutLock()
}

// loadToolsWithoutLock does the actual tool loading without acquiring locks
// Caller must hold the appropriate lock
func (c *MCPClient) loadToolsWithoutLock() {
	if c.closed {
		return
	}

	// Check if server supports tools
	if c.serverInfo == nil || c.serverInfo.Capabilities.Tools == nil {
		klog.V(2).Infof("MCP server does not support tools")
		return
	}

	// Try to load tools with a reasonable timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	klog.V(2).Infof("Loading MCP tools on-demand...")

	if c.client == nil {
		klog.Warningf("Cannot load tools: MCP client is nil")
		return
	}

	request := mcp.ListToolsRequest{}
	tools, err := c.client.ListTools(ctx, request)
	if err != nil {
		klog.Warningf("Failed to load tools on-demand: %v", err)
		return
	}

	if tools == nil {
		klog.Warningf("Cannot load tools: received nil tools response")
		return
	}

	// Successfully loaded tools
	c.availableTools = make([]mcp.Tool, 0, len(tools.Tools))
	c.availableTools = append(c.availableTools, tools.Tools...)

	klog.Infof("Successfully loaded %d MCP tools on-demand", len(c.availableTools))
}

// GetTools returns the available MCP tools.
func (c *MCPClient) GetTools() []MCPTool {
	c.mu.Lock() // Use write lock to avoid deadlock with loadToolsWithoutLock
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	// Check if server supports tools
	if c.serverInfo == nil || c.serverInfo.Capabilities.Tools == nil {
		klog.V(2).Infof("MCP server does not support tools")
		return []MCPTool{}
	}

	// If tools are not loaded yet, try to load them
	if len(c.availableTools) == 0 {
		c.loadToolsWithoutLock() // Call lock-free version to avoid deadlock
	}

	// Convert and return tools
	tools := make([]MCPTool, 0, len(c.availableTools))
	for _, tool := range c.availableTools {
		mcpTool := FromStandardTool(tool)
		tools = append(tools, mcpTool)
	}
	return tools
}

// HasToolsSupport returns true if the server supports tools
func (c *MCPClient) HasToolsSupport() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.serverInfo != nil && c.serverInfo.Capabilities.Tools != nil
}

// CallTool executes a tool on the MCP server.
func (c *MCPClient) CallTool(toolName string, parameters map[string]interface{}) (string, error) {
	// Check if client is closed
	c.mu.RLock()
	closed := c.closed
	c.mu.RUnlock()

	if closed {
		return "", errors.New("MCP client is closed")
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.config.RequestTimeout)
	defer cancel()

	// Create tool call request
	request := mcp.CallToolRequest{}
	request.Params.Name = toolName
	request.Params.Arguments = parameters

	// Execute tool call
	result, err := c.client.CallTool(ctx, request)
	if err != nil {
		return "", fmt.Errorf("failed to call tool %s: %w", toolName, err)
	}

	// Extract text content from result
	var content strings.Builder
	for _, item := range result.Content {
		if textContent, ok := mcp.AsTextContent(item); ok && textContent.Text != "" {
			content.WriteString(textContent.Text)
		}
	}

	klog.Infof("Tool call %s completed successfully", toolName)
	return content.String(), nil
}

// Close terminates the MCP client and cleans up resources.
func (c *MCPClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return
	}
	c.closed = true

	klog.Infof("Closing MCP client...")

	// Close MCP client with timeout
	if c.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		done := make(chan error, 1)
		go func() {
			done <- c.client.Close()
		}()

		select {
		case err := <-done:
			if err != nil {
				klog.Warningf("Failed to close MCP client: %v", err)
			} else {
				klog.Infof("MCP client closed successfully")
			}
		case <-ctx.Done():
			klog.Warningf("MCP client close timed out")
		}
	}

	// Clear tools and resources
	c.availableTools = nil
	c.availableResources = nil
}

// ResetToolsState resets the tool loading state to allow retry
func (c *MCPClient) ResetToolsState() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.availableTools = nil
	klog.V(2).Infof("MCP tools state reset")
}

// FormatToolsForOpenAI converts MCP tools into the format expected by OpenAI.
func (c *MCPClient) FormatToolsForOpenAI() []openai.Tool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil
	}

	tools := make([]openai.Tool, 0, len(c.availableTools))
	for _, tool := range c.availableTools {
		tools = append(tools, openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        "mcp_" + tool.Name,
				Description: tool.Description,
				Parameters:  tool.InputSchema,
			},
		})
	}
	return tools
}

// ListResources fetches and returns all available resources from the MCP server
func (c *MCPClient) ListResources() ([]mcp.Resource, error) {
	// Check if client is closed and server supports resources (use short-lived lock)
	c.mu.RLock()
	closed := c.closed
	supportsResources := c.serverInfo != nil && c.serverInfo.Capabilities.Resources != nil
	c.mu.RUnlock()

	if closed {
		return nil, errors.New("MCP client is closed")
	}

	if !supportsResources {
		return nil, fmt.Errorf("server does not support resources")
	}

	ctx, cancel := context.WithTimeout(context.Background(), c.config.RequestTimeout)
	defer cancel()

	resourcesRequest := mcp.ListResourcesRequest{}
	resourcesResult, err := c.client.ListResources(ctx, resourcesRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to list resources: %w", err)
	}

	// Cache the resources
	func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.availableResources = resourcesResult.Resources
	}()

	return resourcesResult.Resources, nil
}

// GetResources returns the cached list of resources (call ListResources first)
func (c *MCPClient) GetResources() []mcp.Resource {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return nil
	}

	resources := make([]mcp.Resource, len(c.availableResources))
	copy(resources, c.availableResources)
	return resources
}
