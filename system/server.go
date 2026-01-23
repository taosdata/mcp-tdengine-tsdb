package system

import (
	"fmt"
	"log"
	"os"

	"github.com/taosdata/mcp-tdengine-tsdb/config"
	"github.com/taosdata/mcp-tdengine-tsdb/db"
	"github.com/taosdata/mcp-tdengine-tsdb/tool"

	"github.com/mark3labs/mcp-go/server"
)

func CreateServer(conf *config.Config) *server.MCPServer {
	s := server.NewMCPServer(
		"mcp-tdengine-tsdb",
		"0.1.0",
	)

	//tools
	tool.RegisterTDengineShowTool(s)
	tool.RegisterTDengineInfoTool(s)
	tool.RegisterTDengineQueryTool(s)
	tool.RegisterTDengineDescribeTableTool(s)

	// better be a resource file, but some client may not support resource file loading
	if conf.SchemaOverviewFilePath != "" {
		content, err := os.ReadFile(conf.SchemaOverviewFilePath)
		if err != nil {
			log.Fatalf("failed to read schema overview file: %v", err)
		}
		tool.RegisterGetSchemaOverviewTool(s, string(content))
	}
	return s
}

func InitDB(conf *config.Config) {
	dsn := conf.DSN
	if dsn == "" {
		dsn = fmt.Sprintf("%s:%s@ws(%s:%d)/%s", conf.User, conf.Pass, conf.Host, conf.Port, conf.DB)
	}
	db.Init(dsn)
}

func Start() {
	conf, err := config.InitConfig()
	if err != nil {
		log.Fatalf("failed to initialize config: %v", err)
	}
	InitDB(conf)
	s := CreateServer(conf)
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
