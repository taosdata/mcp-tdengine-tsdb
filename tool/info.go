package tool

import (
	"context"

	"github.com/taosdata/mcp-tdengine-tsdb/db"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterTDengineInfoTool(s *server.MCPServer) {
	// tdengine_info
	infoTool := mcp.NewTool(
		"info",
		mcp.WithDescription("Provides information about the TDengine database server, including current time, timezone, client and server versions, server status, current user, and current database."),
	)
	s.AddTool(infoTool, handleTDengineInfoTool)
}

func handleTDengineInfoTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query := "SELECT NOW() as `current_time`, TIMEZONE() as `timezone`, CLIENT_VERSION() as `client_version`, SERVER_VERSION() as `server_version`, SERVER_STATUS() as `server_status`, CURRENT_USER() as `current_user`, DATABASE() as `current_database`"
	result, err := db.HandleQuery(query, -1)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(result), nil
}
