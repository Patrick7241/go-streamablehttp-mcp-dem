package resources

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func Add(s *server.MCPServer) {
	s.AddResource(
		mcp.NewResource(
			"docs://readme",
			"Project README",
			mcp.WithResourceDescription("this is a resource test"),
			mcp.WithMIMEType("text/markdown"),
		),
		handleReadme,
	)
}

func handleReadme(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		return nil, fmt.Errorf("failed to read README.md: %w", err)
	}
	return []mcp.ResourceContents{
		&mcp.BlobResourceContents{
			URI:  request.Params.URI,
			Blob: string(data),
		},
	}, nil
}
