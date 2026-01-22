package tool

import (
	"context"
	"fmt"
	"strings"

	"github.com/taosdata/mcp-tdengine-tsdb/db"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterTDengineQueryTool(s *server.MCPServer) {
	queryTool := mcp.NewTool(
		"query",
		mcp.WithDescription("Execute TDengine queries and retrieve results, only supports select statements"),
		mcp.WithString(
			QuerySQLParamName,
			mcp.Description("The TDengine query to execute, must be a select statement"),
			mcp.Required(),
			mcp.MaxLength(ValidMaxQueryLength),
			mcp.MinLength(8), // "select 1" length is 8
		),
		mcp.WithNumber(
			MaxRowsParamName,
			mcp.Required(),
			mcp.Description("The maximum number of rows to return, default is 500, -1 means no limit"),
			mcp.DefaultNumber(DefaultMaxRows),
		),
	)
	s.AddTool(queryTool, handleTDengineQueryTool)
}

func handleTDengineQueryTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query := strings.TrimSpace(request.GetString(QuerySQLParamName, ""))
	err := checkSelectQuery(query)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	maxRows := request.GetInt(MaxRowsParamName, DefaultMaxRows)
	result, err := db.HandleQuery(wrapQuery(query, maxRows), maxRows)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(result), nil
}

const ValidMaxQueryLength = MaxQueryLength - len("select * from () limit 9223372036854775807")

func checkSelectQuery(query string) error {
	if len(query) < 8 || strings.ToLower(query[:6]) != "select" {
		return fmt.Errorf("only select statements are allowed")
	}
	if len(query) > ValidMaxQueryLength {
		return fmt.Errorf("query length exceeds maximum allowed length of %d", ValidMaxQueryLength)
	}
	return nil
}

func wrapQuery(query string, maxRows int) string {
	return fmt.Sprintf("select * from (%s) limit %d", query, maxRows)
}
