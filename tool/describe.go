package tool

import (
	"context"

	"github.com/taosdata/mcp-tdengine-tsdb/db"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterTDengineDescribeTableTool(s *server.MCPServer) {
	// tdengine_describe_table
	infoTool := mcp.NewTool(
		"describe_table",
		mcp.WithDescription("Describes the schema of a specified TDengine table"),
		mcp.WithString(TableParamName, mcp.Required(), mcp.Description("The name of the table to describe")),
		mcp.WithString(DatabaseParamName, mcp.Description("The name of the database containing the table")),
	)
	s.AddTool(infoTool, handleTDengineDescribeTableTool)
}

func handleTDengineDescribeTableTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	sqlBuilder := getStringBuilder()
	sqlBuilder.WriteString("DESC ")
	err := writeFullTableName(sqlBuilder, request.GetArguments())
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	result, err := db.HandleQuery(sqlBuilder.String(), -1)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(result), nil
}
