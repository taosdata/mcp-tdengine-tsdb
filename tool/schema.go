package tool

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterGetSchemaOverviewTool(s *server.MCPServer, extraInfo string) {
	result := mcp.NewToolResultText(extraInfo)
	infoTool := mcp.NewTool(
		"get_schema_overview",
		mcp.WithDescription("Get database structure overview, including definition information (names, descriptions, units, etc.) of TDengine database, super tables, fields, and tags. The returned content may not include all database objects."),
	)
	s.AddTool(infoTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return result, nil
	})
}
