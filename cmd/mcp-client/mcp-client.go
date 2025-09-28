package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

func main() {
	mcpClient, err := client.NewStreamableHttpClient("your-mcp-server")
	if err != nil {
		log.Fatalf("Failed to create MCP client: %v", err)
	}

	ctx := context.Background()
	err = mcpClient.Start(ctx)
	if err != nil {
		return
	}

	req := mcp.InitializeRequest{
		Request: mcp.Request{},
		Params:  mcp.InitializeParams{},
	}
	_, err = mcpClient.Initialize(ctx, req)
	if err != nil {
		return
	}

	listToolsExample(mcpClient)
}

func listToolsExample(mcpClient *client.Client) {
	ctx := context.Background()

	var req mcp.ListToolsRequest

	tools, err := mcpClient.ListTools(ctx, req)
	if err != nil {
		log.Printf("Error listing tools: %v", err)
		return
	}

	for _, tool := range tools.Tools {
		fmt.Printf("- %s: %s %s\n", tool.Name, tool.Description, tool.InputSchema)
	}
}
