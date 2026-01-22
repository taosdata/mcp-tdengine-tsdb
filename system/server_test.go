package system

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/taosdata/mcp-tdengine-tsdb/config"
	"github.com/taosdata/mcp-tdengine-tsdb/db"
	"github.com/taosdata/mcp-tdengine-tsdb/tool"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	err := ExecSql("", "create database if not exists test")
	if err != nil {
		panic(err)
	}
	err = ExecSql("test",
		"CREATE STABLE `meters` (`ts` TIMESTAMP, `current` FLOAT, `voltage` INT, `phase` FLOAT) TAGS (`groupid` INT, `location` VARCHAR(24))",
		"CREATE TABLE IF NOT EXISTS `d1` USING `meters` (`groupid`, `location`) TAGS (3, \"California.Campbell\")",
		"CREATE TABLE IF NOT EXISTS `d2` USING `meters` (`groupid`, `location`) TAGS (6, \"California.Sunnyvale\")",
		"CREATE TABLE IF NOT EXISTS `d3` USING `meters` (`groupid`, `location`) TAGS (5, \"California.PaloAlto\")",
		"INSERT INTO `d1` VALUES (\"2026-01-22 00:00:00\", 6.8359, 253, 148)(\"2026-01-22 00:00:01\", 7.8359, 220, 140)",
		"INSERT INTO `d2` VALUES (\"2026-01-22 00:00:00\", 6.8359, 253, 148)(\"2026-01-22 00:00:01\", 7.8359, 220, 140)",
		"INSERT INTO `d3` VALUES (\"2026-01-22 00:00:00\", 6.8359, 253, 148)(\"2026-01-22 00:00:01\", 7.8359, 220, 140)",
		"CREATE VTABLE IF NOT EXISTS v1 (ts timestamp, c1 float from d1.current)",
		"CREATE RSMA IF NOT EXISTS test_rsma ON meters FUNCTION(max(current)) INTERVAL(1s)",
		"CREATE VIEW test_view AS SELECT ts FROM d1",
	)
	if err != nil {
		panic(err)
	}
	code := m.Run()
	_ = ExecSql("", "drop database if exists test")
	os.Exit(code)
}
func createTestConfig() *config.Config {
	return &config.Config{
		Host:                   "localhost",
		User:                   "root",
		Pass:                   "taosdata",
		Port:                   6041,
		DB:                     "test",
		SchemaOverviewFilePath: "testdata/desc.json",
	}
}

func ExecSql(db string, queries ...string) error {
	conn, err := sql.Open("taosWS", fmt.Sprintf("root:taosdata@ws(localhost:6041)/%s", db))
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()
	for i := 0; i < len(queries); i++ {
		_, err = conn.Exec(queries[i])
		if err != nil {
			return err
		}
	}
	return nil
}

func cleanDB() {
	db.Cleanup()
}

type ExpectedTool struct {
	Name        string
	Description string
	Required    []string
	Properties  map[string]any
}

type TestClient struct {
	client *client.Client
	ctx    context.Context
	cancel context.CancelFunc
}

func createServer(t *testing.T) *TestClient {
	conf := createTestConfig()
	cleanDB()
	InitDB(conf)
	s := CreateServer(conf)
	mcpClient, err := client.NewInProcessClient(s)
	require.NoError(t, err)
	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "Client Test",
		Version: "1.0.0",
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	initResult, err := mcpClient.Initialize(ctx, initRequest)
	require.NoError(t, err)
	t.Logf(
		"init success: \n server:%s\n version:%s\n",
		initResult.ServerInfo.Name,
		initResult.ServerInfo.Version,
	)
	return &TestClient{
		client: mcpClient,
		ctx:    ctx,
		cancel: cancel,
	}
}

func (c *TestClient) close(t *testing.T) {
	c.cancel()
	err := c.client.Close()
	assert.NoError(t, err)
}
func TestTools(t *testing.T) {
	c := createServer(t)
	defer c.close(t)
	mcpClient := c.client
	toolsRequest := mcp.ListToolsRequest{}
	tools, err := mcpClient.ListTools(c.ctx, toolsRequest)
	require.NoError(t, err)
	expectTools := []ExpectedTool{
		{
			Name:        "describe_table",
			Description: "Describes the schema of a specified TDengine table",
			Required:    []string{tool.TableParamName},
			Properties: map[string]any{
				tool.DatabaseParamName: map[string]any{
					"type":        "string",
					"description": "The name of the database containing the table",
				},
				tool.TableParamName: map[string]any{
					"type":        "string",
					"description": "The name of the table to describe",
				},
			},
		},
		{
			Name:        "get_schema_overview",
			Description: "Get database structure overview, including definition information (names, descriptions, units, etc.) of TDengine database, super tables, fields, and tags. The returned content may not include all database objects.",
			Required:    nil,
			Properties:  nil,
		},
		{
			Name:        "info",
			Description: "Provides information about the TDengine database server, including current time, timezone, client and server versions, server status, current user, and current database.",
			Required:    nil,
			Properties:  nil,
		},
		{
			Name:        "query",
			Description: "Execute TDengine queries and retrieve results, only supports select statements",
			Required:    []string{tool.QuerySQLParamName, tool.MaxRowsParamName},
			Properties: map[string]any{
				tool.QuerySQLParamName: map[string]any{
					"type":        "string",
					"description": "The TDengine query to execute, must be a select statement",
					"maxLength":   float64(tool.ValidMaxQueryLength),
					"minLength":   float64(8),
				},
				tool.MaxRowsParamName: map[string]any{
					"type":        "number",
					"description": "The maximum number of rows to return, default is 500, -1 means no limit",
					"default":     float64(tool.DefaultMaxRows),
				},
			},
		},
		{
			Name:        "show",
			Description: "Query TDengine metadata using SHOW statements",
			Required:    []string{tool.MetadataParamName},
			Properties: map[string]any{
				tool.MetadataParamName: map[string]any{
					"type":        "string",
					"description": "List of metadata items to show (e.g., databases, stables, tables, users)",
					"items": map[string]any{
						"type": "string",
						"enum": []interface{}{
							"ALIVE",
							"ANODES",
							"ANODES FULL",
							"APPS",
							"ARBGROUPS",
							"BNODES",
							"CLUSTER",
							"CLUSTER ALIVE",
							"CLUSTER MACHINES",
							"CLUSTER VARIABLES",
							"COMPACT",
							"COMPACTS",
							"CONNECTIONS",
							"CONSUMERS",
							"CREATE DATABASE",
							"CREATE RSMA",
							"CREATE STABLE",
							"CREATE TABLE",
							"CREATE VIEW",
							"CREATE VTABLE",
							"DATABASES",
							"DISK_INFO",
							"DNODE VARIABLES",
							"DNODES",
							"ENCRYPTIONS",
							"ENCRYPT_ALGORITHMS",
							"ENCRYPT_STATUS",
							"FUNCTIONS",
							"GRANTS",
							"GRANTS FULL",
							"GRANTS LOGS",
							"INDEXES",
							"INSTANCES",
							"LOCAL VARIABLES",
							"MNODES",
							"MOUNTS",
							"QNODES",
							"QUERIES",
							"RETENTION",
							"RETENTIONS",
							"ROLE COLUMN PRIVILEGES",
							"ROLE PRIVILEGES",
							"ROLES",
							"RSMAS",
							"SCAN",
							"SCANS",
							"SCORES",
							"SNODES",
							"SSMIGRATES",
							"STABLES",
							"STREAMS",
							"SUBSCRIPTIONS",
							"SYSTEM DATABASES",
							"TABLE DISTRIBUTED",
							"TABLE TAGS",
							"TABLES",
							"TAGS",
							"TOKENS",
							"TOPICS",
							"TRANSACTION",
							"TRANSACTIONS",
							"TSMAS",
							"USER DATABASES",
							"USER PRIVILEGES",
							"USERS",
							"USERS FULL",
							"VARIABLES",
							"VGROUPS",
							"VIEWS",
							"VNODES",
							"VNODES ON DNODE",
							"VTABLES",
							"XNODE",
							"XNODES",
						},
					},
				},
				tool.DatabaseParamName: map[string]any{
					"type":        "string",
					"description": "Database name used to scope SHOW command. REQUIRED for: CREATE DATABASE. OPTIONAL for: ALIVE, CREATE RSMA, CREATE STABLE, CREATE TABLE, CREATE VIEW, CREATE VTABLE, DISK_INFO, INDEXES, RETENTIONS, RSMAS, STABLES, STREAMS, TABLE DISTRIBUTED, TABLE TAGS, TABLES, TAGS, TSMAS, VARIABLES, VGROUPS, VIEWS, VTABLES.",
				},
				tool.TableParamName: map[string]any{
					"type":        "string",
					"description": "Table name used to scope SHOW command. REQUIRED for: CREATE STABLE, CREATE TABLE, CREATE VTABLE, INDEXES, TABLE DISTRIBUTED, TABLE TAGS, TAGS.",
				},
				tool.LikePatternParamName: map[string]any{
					"type":        "string",
					"description": "LIKE pattern used to filter SHOW results. Supports '%' and '_' wildcards and is case-sensitive. OPTIONAL for: CLUSTER VARIABLES, DNODE VARIABLES, INSTANCES, LOCAL VARIABLES, STABLES, TABLES, VARIABLES, VIEWS, VTABLES.",
				},
				tool.MaxRowsParamName: map[string]any{
					"type":        "number",
					"description": "Maximum number of rows to return. -1 means no limit. REQUIRED for: CONNECTIONS, QUERIES, STABLES, TABLES, VTABLES.",
				},
				tool.CompactIDParamName: map[string]any{
					"type":        "number",
					"description": "ID of the compact. REQUIRED for: COMPACT.",
				},
				tool.DNodeIDParamName: map[string]any{
					"type":        "number",
					"description": "ID of the dnode. REQUIRED for: DNODE VARIABLES, VNODES ON DNODE.",
				},
				tool.RetentionIDParamName: map[string]any{
					"type":        "number",
					"description": "ID of the retention. REQUIRED for: RETENTION.",
				},
				tool.RSMANameParamName: map[string]any{
					"type":        "string",
					"description": "Name of the rsma used to scope SHOW command. REQUIRED for: CREATE RSMA.",
				},
				tool.ScanIDParamName: map[string]any{
					"type":        "number",
					"description": "ID of the scan. REQUIRED for: SCAN.",
				},
				tool.TagListParamName: map[string]any{
					"type":        "string",
					"description": "Comma-separated list of tags to show for a super table. OPTIONAL for: TABLE TAGS.",
				},
				tool.TransactionIDParamName: map[string]any{
					"type":        "number",
					"description": "ID of the transaction. REQUIRED for: TRANSACTION.",
				},
				tool.ViewNameParamName: map[string]any{
					"type":        "string",
					"description": "View name used to scope SHOW command. REQUIRED for: CREATE VIEW.",
				},
				tool.XnodeTypeParamName: map[string]any{
					"type":        "string",
					"description": "Type of taosx node. REQUIRED for: XNODE.",
					"items": map[string]any{
						"type": "string",
						"enum": []interface{}{"tasks", "agents", "jobs"},
					},
				},
			},
		},
	}

	for i, tool := range tools.Tools {
		expect := expectTools[i]
		assert.Equal(t, expect.Name, tool.Name)
		assert.Equal(t, expect.Description, tool.Description)
		assert.Equal(t, expect.Required, tool.InputSchema.Required)
		assert.Equal(t, expect.Properties, tool.InputSchema.Properties)
	}
}

func TestShow(t *testing.T) {
	c := createServer(t)
	defer c.close(t)
	mcpClient := c.client
	ctx := c.ctx
	tests := []struct {
		name     string
		metadata string
		args     map[string]interface{}
		wantErr  bool
	}{
		//ALIVE ANODES ANODES FULL APPS ARBGROUPS BNODES CLUSTER CLUSTER ALIVE CLUSTER MACHINES CLUSTER VARIABLES COMPACT COMPACTS CONNECTIONS CONSUMERS CREATE DATABASE CREATE RSMA CREATE STABLE CREATE TABLE CREATE VIEW CREATE VTABLE DATABASES DISK_INFO DNODE VARIABLES DNODES ENCRYPTIONS ENCRYPT_ALGORITHMS ENCRYPT_STATUS FUNCTIONS GRANTS GRANTS FULL GRANTS LOGS INDEXES INSTANCES LOCAL VARIABLES MNODES MOUNTS QNODES QUERIES RETENTION RETENTIONS ROLE COLUMN PRIVILEGES ROLE PRIVILEGES ROLES RSMAS SCAN SCANS SCORES SNODES SSMIGRATES STABLES STREAMS SUBSCRIPTIONS SYSTEM DATABASES TABLE DISTRIBUTED TABLE TAGS TABLES TAGS TOKENS TOPICS TRANSACTION TRANSACTIONS TSMAS USER DATABASES USER PRIVILEGES USERS USERS FULL VARIABLES VGROUPS VIEWS VNODES VNODES ON DNODE VTABLES XNODE XNODES
		{
			name:     "ALIVE",
			metadata: "ALIVE",
			args:     map[string]interface{}{},
		},
		{
			name:     "ANODES",
			metadata: "ANODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "ANODES FULL",
			metadata: "ANODES FULL",
			args:     map[string]interface{}{},
		},
		{
			name:     "APPS",
			metadata: "APPS",
			args:     map[string]interface{}{},
		},
		{
			name:     "ARBGROUPS",
			metadata: "ARBGROUPS",
			args:     map[string]interface{}{},
		},
		{
			name:     "BNODES",
			metadata: "BNODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "CLUSTER",
			metadata: "CLUSTER",
			args:     map[string]interface{}{},
		},
		{
			name:     "CLUSTER ALIVE",
			metadata: "CLUSTER ALIVE",
			args:     map[string]interface{}{},
		},
		{
			name:     "CLUSTER MACHINES",
			metadata: "CLUSTER MACHINES",
			args:     map[string]interface{}{},
		},
		{
			name:     "CLUSTER VARIABLES",
			metadata: "CLUSTER VARIABLES",
			args:     map[string]interface{}{},
		},
		{
			name:     "COMPACT",
			metadata: "COMPACT",
			args: map[string]interface{}{
				tool.CompactIDParamName: 1,
			},
		},
		{
			name:     "COMPACTS",
			metadata: "COMPACTS",
			args:     map[string]interface{}{},
		},
		{
			name:     "CONNECTIONS",
			metadata: "CONNECTIONS",
			args: map[string]interface{}{
				tool.MaxRowsParamName: 10,
			},
		},
		{
			name:     "CONSUMERS",
			metadata: "CONSUMERS",
			args:     map[string]interface{}{},
		},
		{
			name:     "CREATE DATABASE",
			metadata: "CREATE DATABASE",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
			},
		},
		{
			name:     "CREATE RSMA",
			metadata: "CREATE RSMA",
			args: map[string]interface{}{
				tool.RSMANameParamName: "test_rsma",
			},
		},
		{
			name:     "CREATE STABLE",
			metadata: "CREATE STABLE",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.TableParamName:    "meters",
			},
		},
		{
			name:     "CREATE TABLE",
			metadata: "CREATE TABLE",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.TableParamName:    "d1",
			},
		},
		{
			name:     "CREATE VIEW",
			metadata: "CREATE VIEW",
			args: map[string]interface{}{
				tool.ViewNameParamName: "test_view",
			},
		},
		{
			name:     "CREATE VTABLE",
			metadata: "CREATE VTABLE",
			args: map[string]interface{}{
				tool.TableParamName: "v1",
			},
		},
		{
			name:     "DATABASES",
			metadata: "DATABASES",
			args:     map[string]interface{}{},
		},
		{
			name:     "DISK_INFO",
			metadata: "DISK_INFO",
			args:     map[string]interface{}{},
		},
		{
			name:     "DNODE VARIABLES",
			metadata: "DNODE VARIABLES",
			args: map[string]interface{}{
				tool.DNodeIDParamName: 1,
			},
		},
		{
			name:     "DNODES",
			metadata: "DNODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "ENCRYPTIONS",
			metadata: "ENCRYPTIONS",
			args:     map[string]interface{}{},
		},
		{
			name:     "ENCRYPT_ALGORITHMS",
			metadata: "ENCRYPT_ALGORITHMS",
			args:     map[string]interface{}{},
		},
		{
			name:     "ENCRYPT_STATUS",
			metadata: "ENCRYPT_STATUS",
			args:     map[string]interface{}{},
		},
		{
			name:     "FUNCTIONS",
			metadata: "FUNCTIONS",
			args:     map[string]interface{}{},
		},
		{
			name:     "GRANTS",
			metadata: "GRANTS",
			args:     map[string]interface{}{},
		},
		{
			name:     "GRANTS FULL",
			metadata: "GRANTS FULL",
			args:     map[string]interface{}{},
		},
		{
			name:     "GRANTS LOGS",
			metadata: "GRANTS LOGS",
			args:     map[string]interface{}{},
		},
		{
			name:     "INDEXES",
			metadata: "INDEXES",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.TableParamName:    "meters",
			},
		},
		{
			name:     "INSTANCES",
			metadata: "INSTANCES",
			args:     map[string]interface{}{},
		},
		{
			name:     "LOCAL VARIABLES",
			metadata: "LOCAL VARIABLES",
			args:     map[string]interface{}{},
		},
		{
			name:     "MNODES",
			metadata: "MNODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "MOUNTS",
			metadata: "MOUNTS",
			args:     map[string]interface{}{},
		},
		{
			name:     "QNODES",
			metadata: "QNODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "QUERIES",
			metadata: "QUERIES",
			args: map[string]interface{}{
				tool.MaxRowsParamName: 10,
			},
		},
		{
			name:     "RETENTION",
			metadata: "RETENTION",
			args: map[string]interface{}{
				tool.RetentionIDParamName: 1,
			},
		},
		{
			name:     "RETENTIONS",
			metadata: "RETENTIONS",
			args:     map[string]interface{}{},
		},
		{
			name:     "ROLE COLUMN PRIVILEGES",
			metadata: "ROLE COLUMN PRIVILEGES",
			args:     map[string]interface{}{},
		},
		{
			name:     "ROLE PRIVILEGES",
			metadata: "ROLE PRIVILEGES",
			args:     map[string]interface{}{},
		},
		{
			name:     "ROLES",
			metadata: "ROLES",
			args:     map[string]interface{}{},
		},
		{
			name:     "RSMAS",
			metadata: "RSMAS",
			args:     map[string]interface{}{},
		},
		{
			name:     "SCAN",
			metadata: "SCAN",
			args: map[string]interface{}{
				tool.ScanIDParamName: 1,
			},
		},
		{
			name:     "SCANS",
			metadata: "SCANS",
			args:     map[string]interface{}{},
		},
		{
			name:     "SCORES",
			metadata: "SCORES",
			args:     map[string]interface{}{},
			wantErr:  true, // disabled from 3.3.6.4
		},
		{
			name:     "SNODES",
			metadata: "SNODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "SSMIGRATES",
			metadata: "SSMIGRATES",
			args:     map[string]interface{}{},
		},
		{
			name:     "STABLES",
			metadata: "STABLES",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.MaxRowsParamName:  10,
			},
		},
		{
			name:     "STREAMS",
			metadata: "STREAMS",
			args:     map[string]interface{}{},
		},
		{
			name:     "SUBSCRIPTIONS",
			metadata: "SUBSCRIPTIONS",
			args:     map[string]interface{}{},
		},
		{
			name:     "SYSTEM DATABASES",
			metadata: "SYSTEM DATABASES",
			args:     map[string]interface{}{},
		},
		{
			name:     "TABLE DISTRIBUTED",
			metadata: "TABLE DISTRIBUTED",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.TableParamName:    "meters",
			},
		},
		{
			name:     "TABLE TAGS",
			metadata: "TABLE TAGS",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.TableParamName:    "meters",
				tool.TagListParamName:  "groupid,location",
			},
		},
		{
			name:     "TABLES",
			metadata: "TABLES",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.MaxRowsParamName:  10,
			},
		},
		{
			name:     "TAGS",
			metadata: "TAGS",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.TableParamName:    "meters",
			},
		},
		{
			name:     "TOKENS",
			metadata: "TOKENS",
			args:     map[string]interface{}{},
		},
		{
			name:     "TOPICS",
			metadata: "TOPICS",
			args:     map[string]interface{}{},
		},
		{
			name:     "TRANSACTION",
			metadata: "TRANSACTION",
			args: map[string]interface{}{
				tool.TransactionIDParamName: 1,
			},
		},
		{
			name:     "TRANSACTIONS",
			metadata: "TRANSACTIONS",
			args:     map[string]interface{}{},
		},
		{
			name:     "TSMAS",
			metadata: "TSMAS",
			args:     map[string]interface{}{},
		},
		{
			name:     "USER DATABASES",
			metadata: "USER DATABASES",
			args:     map[string]interface{}{},
		},
		{
			name:     "USER PRIVILEGES",
			metadata: "USER PRIVILEGES",
			args:     map[string]interface{}{},
		},
		{
			name:     "USERS",
			metadata: "USERS",
			args:     map[string]interface{}{},
		},
		{
			name:     "USERS FULL",
			metadata: "USERS FULL",
			args:     map[string]interface{}{},
		},
		{
			name:     "VARIABLES",
			metadata: "VARIABLES",
			args:     map[string]interface{}{},
		},
		{
			name:     "VGROUPS",
			metadata: "VGROUPS",
			args:     map[string]interface{}{},
		},
		{
			name:     "VIEWS",
			metadata: "VIEWS",
			args:     map[string]interface{}{},
		},
		{
			name:     "VNODES",
			metadata: "VNODES",
			args:     map[string]interface{}{},
		},
		{
			name:     "VNODES ON DNODE",
			metadata: "VNODES ON DNODE",
			args: map[string]interface{}{
				tool.DNodeIDParamName: 1,
			},
		},
		{
			name:     "VTABLES",
			metadata: "VTABLES",
			args: map[string]interface{}{
				tool.DatabaseParamName: "test",
				tool.MaxRowsParamName:  10,
			},
		},
		{
			name:     "XNODE",
			metadata: "XNODE",
			args: map[string]interface{}{
				tool.XnodeTypeParamName: "tasks",
			},
		},
		{
			name:     "XNODES",
			metadata: "XNODES",
			args:     map[string]interface{}{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			toolRequest := mcp.CallToolRequest{
				Request: mcp.Request{
					Method: "call",
				},
			}
			toolRequest.Params.Name = "show"
			args := tt.args
			args[tool.MetadataParamName] = tt.metadata
			toolRequest.Params.Arguments = args
			// Call the tool
			result, err := mcpClient.CallTool(ctx, toolRequest)
			require.NoError(t, err)
			if tt.wantErr {
				assert.True(t, result.IsError, "expected error but got success")
			} else {
				assert.False(t, result.IsError, result.Content[0])
			}
		})
	}
}

func TestInfo(t *testing.T) {
	c := createServer(t)
	defer c.close(t)
	mcpClient := c.client
	ctx := c.ctx

	toolRequest := mcp.CallToolRequest{
		Request: mcp.Request{
			Method: "call",
		},
	}
	toolRequest.Params.Name = "info"
	// Call the tool
	result, err := mcpClient.CallTool(ctx, toolRequest)
	require.NoError(t, err)
	assert.False(t, result.IsError, result.Content[0])
}

func TestQuery(t *testing.T) {
	c := createServer(t)
	defer c.close(t)
	mcpClient := c.client
	ctx := c.ctx

	toolRequest := mcp.CallToolRequest{
		Request: mcp.Request{
			Method: "call",
		},
	}
	toolRequest.Params.Name = "query"
	toolRequest.Params.Arguments = map[string]interface{}{
		tool.QuerySQLParamName: "SELECT * FROM d1",
		tool.MaxRowsParamName:  10,
	}
	// Call the tool
	result, err := mcpClient.CallTool(ctx, toolRequest)
	require.NoError(t, err)
	assert.False(t, result.IsError, result.Content[0])
}

func TestDescribeTable(t *testing.T) {
	c := createServer(t)
	defer c.close(t)
	mcpClient := c.client
	ctx := c.ctx

	toolRequest := mcp.CallToolRequest{
		Request: mcp.Request{
			Method: "call",
		},
	}
	toolRequest.Params.Name = "describe_table"
	toolRequest.Params.Arguments = map[string]interface{}{
		tool.DatabaseParamName: "test",
		tool.TableParamName:    "meters",
	}
	// Call the tool
	result, err := mcpClient.CallTool(ctx, toolRequest)
	require.NoError(t, err)
	assert.False(t, result.IsError, result.Content[0])
}

func TestGetSchemaOverview(t *testing.T) {
	c := createServer(t)
	defer c.close(t)
	mcpClient := c.client
	ctx := c.ctx

	toolRequest := mcp.CallToolRequest{
		Request: mcp.Request{
			Method: "call",
		},
	}
	toolRequest.Params.Name = "get_schema_overview"
	// Call the tool
	result, err := mcpClient.CallTool(ctx, toolRequest)
	require.NoError(t, err)
	assert.False(t, result.IsError, result.Content[0])
}
