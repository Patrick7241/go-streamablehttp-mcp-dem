package main

import (
	"go-streamablehttp-mcp-demo/common/middleware"
	"go-streamablehttp-mcp-demo/common/resources"
	"go-streamablehttp-mcp-demo/common/tools"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mark3labs/mcp-go/server"
)

var startTime = time.Now()

func main() {
	s := server.NewMCPServer("go-streamablehttp-mcp-server-demo",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithResourceCapabilities(true, true),
	)

	// add mcp resources
	resources.Add(s)

	// register mcp tools
	tools.Register(s)

	router := gin.Default()

	router.Use(middleware.Cors())

	// add mcp endpoint
	mcpHandler := server.NewStreamableHTTPServer(s)
	router.Any("/mcp", gin.WrapH(mcpHandler))

	api := router.Group("/api")
	{
		api.GET("/health", handleHealth) // health check
	}

	log.Println("Starting custom StreamableHTTP server with Gin on :8088")
	if err := router.Run(":8088"); err != nil {
		log.Fatal(err)
	}
}

func handleHealth(c *gin.Context) {
	status := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UnixMilli(),
		"version":   "1.0.0",
		"uptime":    time.Since(startTime).String(),
	}
	c.JSON(http.StatusOK, status)
}
