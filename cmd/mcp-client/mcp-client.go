package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

func main() {
	mcpClient, err := client.NewStreamableHttpClient("http://localhost:8088/mcp")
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

	callResourceExample(mcpClient)
	listToolsExample(mcpClient)
}

func callResourceExample(mcpClient *client.Client) {
	resp, err := mcpClient.ReadResource(context.Background(), mcp.ReadResourceRequest{
		Params: mcp.ReadResourceParams{
			URI:       "docs://readme",
			Arguments: nil,
		},
	})
	if err != nil {
		log.Fatalf("Failed to read resource: %v", err)
	}

	for _, c := range resp.Contents {
		if blob, ok := c.(mcp.BlobResourceContents); ok {
			fmt.Println(blob.Blob)
		} else {
			fmt.Printf("Received other type of content: %+v\n", c)
		}
	}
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
