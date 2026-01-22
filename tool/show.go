package tool

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/taosdata/mcp-tdengine-tsdb/db"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func RegisterTDengineShowTool(s *server.MCPServer) {
	// tdengine_show
	maxRowsOpt := generateShowToolRowsParamOption("Maximum number of rows to return. -1 means no limit.")
	taosxTypeOpt := generateShowToolEnumParamOption(XnodeTypeParamName, "Type of taosx node.", []string{"tasks", "agents", "jobs"})
	databaseOpt := generateShowToolStringParamOption(DatabaseParamName, "Database name used to scope SHOW command.")
	tableOpt := generateShowToolStringParamOption(TableParamName, "Table name used to scope SHOW command.")
	likePatternOpt := generateShowToolStringParamOption(LikePatternParamName, "LIKE pattern used to filter SHOW results. Supports '%' and '_' wildcards and is case-sensitive.")
	viewNameOpt := generateShowToolStringParamOption(ViewNameParamName, "View name used to scope SHOW command.")
	rsmaNameOpt := generateShowToolStringParamOption(RSMANameParamName, "Name of the rsma used to scope SHOW command.")
	tagListOpt := generateShowToolStringParamOption(TagListParamName, "Comma-separated list of tags to show for a super table.")
	dnodeIDOpt := generateShowToolNumberParamOption(DNodeIDParamName, "ID of the dnode.")
	transactionIDOpt := generateShowToolNumberParamOption(TransactionIDParamName, "ID of the transaction.")
	compactIDOpt := generateShowToolNumberParamOption(CompactIDParamName, "ID of the compact.")
	scanIDOpt := generateShowToolNumberParamOption(ScanIDParamName, "ID of the scan.")
	retentionIDOpt := generateShowToolNumberParamOption(RetentionIDParamName, "ID of the retention.")

	showTool := mcp.NewTool(
		"show",
		mcp.WithDescription("Query TDengine metadata using SHOW statements"),
		mcp.WithString(MetadataParamName,
			mcp.Description("List of metadata items to show (e.g., databases, stables, tables, users)"),
			mcp.Required(),
			mcp.WithStringEnumItems(showableMetadataList),
		),
		maxRowsOpt,
		databaseOpt,
		taosxTypeOpt,
		tableOpt,
		likePatternOpt,
		viewNameOpt,
		rsmaNameOpt,
		dnodeIDOpt,
		transactionIDOpt,
		compactIDOpt,
		scanIDOpt,
		retentionIDOpt,
		tagListOpt,
	)
	s.AddTool(showTool, handleShowTool)
}

func getStringBuilder() *strings.Builder {
	return &strings.Builder{}
}

type ShowRule struct {
	Description     string
	RequiredParams  []string
	OptionalParams  []string
	RecommendedRows bool
	GenerateSql     func(args map[string]any) (string, error)
}

var showRules = map[string]ShowRule{
	"XNODES": {
		Description: "show all taosx nodes",
	},

	"XNODE": {
		Description:    "show taosx node by taosx_type(available types: 'tasks', 'agents', 'jobs')",
		RequiredParams: []string{XnodeTypeParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			taosxType, ok := args[XnodeTypeParamName].(string)
			if !ok {
				return "", fmt.Errorf("taosx_type parameter must be a string")
			}
			return fmt.Sprintf("SHOW XNODE %s", taosxType), nil
		},
	},

	"DNODES": {
		Description: "show all dnodes",
	},

	"USERS": {
		Description: "show all users",
	},
	"USERS FULL": {
		Description: "show all users with full info",
	},
	"USER PRIVILEGES": {
		Description: "show all user privileges",
	},

	"ROLES": {
		Description: "show all roles",
	},
	"ROLE PRIVILEGES": {
		Description: "show all role privileges",
	},
	"ROLE COLUMN PRIVILEGES": {
		Description: "show all role column privileges",
	},

	"DATABASES": {
		Description: "show all databases",
	},
	"USER DATABASES": {
		Description: "show all databases created by the current user",
	},
	"SYSTEM DATABASES": {
		Description: "show all system databases",
	},

	"TABLES": {
		Description:    "show all common tables. database optional, like_pattern optional",
		OptionalParams: []string{DatabaseParamName, LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowTableSql(args, "TABLES")
		},
		RecommendedRows: true,
	},
	"VTABLES": {
		Description:    "show all virtual tables. database optional, like_pattern optional",
		OptionalParams: []string{DatabaseParamName, LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowTableSql(args, "VTABLES")
		},
		RecommendedRows: true,
	},
	"STABLES": {
		Description:    "show all super tables. database optional, like_pattern optional",
		OptionalParams: []string{DatabaseParamName, LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowTableSql(args, "STABLES")
		},
		RecommendedRows: true,
	},

	"VGROUPS": {
		Description:    "show all vgroups, database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("VGROUPS")
			return sqlBuilder.String(), nil
		},
	},

	"MNODES": {
		Description: "show all mnodes",
	},
	"QNODES": {
		Description: "show all qnodes",
	},
	"ANODES": {
		Description: "show all anodes status",
	},
	"ANODES FULL": {
		Description: "show anodes available algo info",
	},
	"ARBGROUPS": {
		Description: "show all arbgroups",
	},

	"FUNCTIONS": {
		Description: "show user defined functions",
	},

	"INDEXES": {
		Description:    "show indexes of a table. table required, database optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW INDEXES FROM ")
			err := writeFullTableName(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},

	"STREAMS": {
		Description:    "show streams. database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("STREAMS")
			return sqlBuilder.String(), nil
		},
	},

	"APPS": {
		Description: "show client apps",
	},
	"CONNECTIONS": {
		Description:     "show all connections",
		RecommendedRows: true,
	},

	"GRANTS": {
		Description: "show grants info",
	},
	"GRANTS FULL": {
		Description: "show grants full info",
	},
	"GRANTS LOGS": {
		Description: "show grants logs",
	},

	"INSTANCES": {
		Description:    "show instance(taosadapter) info, like_pattern optional",
		OptionalParams: []string{LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW INSTANCES")
			err := writeLikePatternCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},

	"CLUSTER MACHINES": {
		Description: "show cluster machines",
	},
	"MOUNTS": {
		Description: "show mounts info",
	},

	"CREATE DATABASE": {
		Description:    "show create database statement. database required",
		RequiredParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			database, err := getStringParam(args, DatabaseParamName, true)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("SHOW CREATE DATABASE `%s`", database), nil
		},
	},

	"CREATE TABLE": {
		Description:    "show create table statement. table required, database optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowCreateTableSql(args, "TABLE")
		},
	},
	"CREATE VTABLE": {
		Description:    "show create virtual table statement. table required, database optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowCreateTableSql(args, "VTABLE")
		},
	},
	"CREATE STABLE": {
		Description:    "show create table statement. table required, database optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowCreateTableSql(args, "STABLE")
		},
	},

	"ENCRYPTIONS": {
		Description: "show node key status",
	},
	"ENCRYPT_ALGORITHMS": {
		Description: "show supported encryption algorithms",
	},
	"ENCRYPT_STATUS": {
		Description: "show encryption status",
	},
	"QUERIES": {
		Description:     "show running queries",
		RecommendedRows: true,
	},
	"SCORES": {
		Description: "show system scores",
	},
	"TOPICS": {
		Description: "show all topics",
	},

	"VARIABLES": {
		Description:    "show all variables. like_pattern optional",
		OptionalParams: []string{DatabaseParamName, LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowVariablesSql(args, "")
		},
	},
	"CLUSTER VARIABLES": {
		Description:    "show cluster variables. like_pattern optional",
		OptionalParams: []string{LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowVariablesSql(args, "CLUSTER")
		},
	},
	"LOCAL VARIABLES": {
		Description:    "show local variables. like_pattern optional",
		OptionalParams: []string{LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			return generateShowVariablesSql(args, "LOCAL")
		},
	},
	"DNODE VARIABLES": {
		Description:    "show dnode variables. dnode_id required, like_pattern optional",
		RequiredParams: []string{DNodeIDParamName},
		OptionalParams: []string{LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			dnodeID, err := getIntParam(args, DNodeIDParamName, true)
			if err != nil {
				return "", err
			}
			return generateShowVariablesSql(args, "DNODE "+dnodeID)
		},
	},

	"SNODES": {
		Description: "show all snodes",
	},
	"BNODES": {
		Description: "show all bnodes",
	},
	"CLUSTER": {
		Description: "show cluster info",
	},

	"TRANSACTIONS": {
		Description: "show all transactions",
	},
	"TRANSACTION": {
		Description:    "show transaction info by id. transaction_id required",
		RequiredParams: []string{TransactionIDParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			transactionID, err := getIntParam(args, TransactionIDParamName, true)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("SHOW TRANSACTION %s", transactionID), nil
		},
	},

	"TABLE DISTRIBUTED": {
		Description:    "show table distributed info. table required, database optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW TABLE DISTRIBUTED ")
			err := writeFullTableName(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},

	"CONSUMERS": {
		Description: "show all consumers",
	},
	"SUBSCRIPTIONS": {
		Description: "show all subscriptions",
	},

	"TAGS": {
		Description:    "show tags of a sub table. table required, database optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW TAGS FROM ")
			err := writeFullTableName(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},
	"TABLE TAGS": {
		Description:    "show table tags of super table. table required, database optional, tag_list optional",
		RequiredParams: []string{TableParamName},
		OptionalParams: []string{DatabaseParamName, TagListParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			tagList, err := getStringParam(args, TagListParamName, false)
			if err != nil {
				return "", err
			}
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW TABLE TAGS ")
			if tagList != "" {
				sqlBuilder.WriteString(tagList)
				sqlBuilder.WriteByte(' ')
			}
			sqlBuilder.WriteString("FROM ")
			err = writeFullTableName(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},

	"VNODES ON DNODE": {
		Description:    "show vnodes on a dnode. dnode_id required",
		RequiredParams: []string{DNodeIDParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			dnodeID, err := getIntParam(args, DNodeIDParamName, true)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("SHOW VNODES ON DNODE %s", dnodeID), nil
		},
	},
	"VNODES": {
		Description: "show all vnodes",
	},

	"ALIVE": {
		Description:    "show database alive info. database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("ALIVE")
			return sqlBuilder.String(), nil
		},
	},
	"CLUSTER ALIVE": {
		Description: "show cluster alive info",
	},

	"VIEWS": {
		Description:    "show all views. database optional, like_pattern optional",
		OptionalParams: []string{DatabaseParamName, LikePatternParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("VIEWS")
			err = writeLikePatternCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},

	"CREATE VIEW": {
		Description:    "show create view statement. view_name required, database optional",
		RequiredParams: []string{ViewNameParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW CREATE VIEW ")
			err := writeFullViewName(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},

	"COMPACTS": {
		Description: "show all compacts",
	},
	"COMPACT": {
		Description:    "show compact info by id. compact_id required",
		RequiredParams: []string{CompactIDParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			compactID, err := getIntParam(args, CompactIDParamName, true)
			if err != nil {
				return "", err
			}
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW COMPACT ")
			sqlBuilder.WriteString(compactID)
			return sqlBuilder.String(), nil
		},
	},

	"DISK_INFO": {
		Description:    "show disk info. database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("DISK_INFO")
			return sqlBuilder.String(), nil
		},
	},
	"SCANS": {
		Description: "show all scans",
	},
	"SCAN": {
		Description:    "show scan info by id. scan_id required",
		RequiredParams: []string{ScanIDParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			scanID, err := getIntParam(args, ScanIDParamName, true)
			if err != nil {
				return "", err
			}
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW SCAN ")
			sqlBuilder.WriteString(scanID)
			return sqlBuilder.String(), nil
		},
	},

	"SSMIGRATES": {
		Description: "show all ssmigrates",
	},
	"TOKENS": {
		Description: "show all tokens",
	},

	"CREATE RSMA": {
		Description:    "show create rsma statement. rsma_name required, database optional",
		RequiredParams: []string{RSMANameParamName},
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW CREATE RSMA ")
			err := writeFullRSMAName(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			return sqlBuilder.String(), nil
		},
	},
	"RSMAS": {
		Description:    "show rsmas. database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("RSMAS")
			return sqlBuilder.String(), nil
		},
	},

	"RETENTIONS": {
		Description:    "show all retentions. database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("RETENTIONS")
			return sqlBuilder.String(), nil
		},
	},
	"RETENTION": {
		Description:    "show retention info by id. retention_id required",
		RequiredParams: []string{RetentionIDParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			retentionID, err := getIntParam(args, RetentionIDParamName, true)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("SHOW RETENTION %s", retentionID), nil
		},
	},

	"TSMAS": {
		Description:    "show all tsmas. database optional",
		OptionalParams: []string{DatabaseParamName},
		GenerateSql: func(args map[string]any) (string, error) {
			sqlBuilder := getStringBuilder()
			sqlBuilder.WriteString("SHOW ")
			err := writeDatabaseNameCond(sqlBuilder, args)
			if err != nil {
				return "", err
			}
			sqlBuilder.WriteString("TSMAS")
			return sqlBuilder.String(), nil
		},
	},
}

func generateShowTableSql(args map[string]any, tableType string) (string, error) {
	sqlBuilder := getStringBuilder()
	sqlBuilder.WriteString("SHOW ")
	err := writeDatabaseNameCond(sqlBuilder, args)
	if err != nil {
		return "", err
	}
	sqlBuilder.WriteString(tableType)
	err = writeLikePatternCond(sqlBuilder, args)
	if err != nil {
		return "", err
	}
	return sqlBuilder.String(), nil
}

func generateShowCreateTableSql(args map[string]any, tableType string) (string, error) {
	sqlBuilder := getStringBuilder()
	sqlBuilder.WriteString("SHOW CREATE ")
	sqlBuilder.WriteString(tableType)
	sqlBuilder.WriteByte(' ')
	err := writeFullTableName(sqlBuilder, args)
	if err != nil {
		return "", err
	}
	return sqlBuilder.String(), nil
}

func generateShowVariablesSql(args map[string]any, scope string) (string, error) {
	sqlBuilder := getStringBuilder()
	sqlBuilder.WriteString("SHOW ")
	if scope != "" {
		sqlBuilder.WriteString(scope)
		sqlBuilder.WriteByte(' ')
	}
	sqlBuilder.WriteString("VARIABLES")
	err := writeLikePatternCond(sqlBuilder, args)
	if err != nil {
		return "", err
	}
	return sqlBuilder.String(), nil
}

func writeFullRSMAName(builder *strings.Builder, args map[string]any) error {
	return writeFullName(builder, RSMANameParamName, args)
}
func writeFullTableName(builder *strings.Builder, args map[string]any) error {
	return writeFullName(builder, TableParamName, args)
}
func writeFullViewName(builder *strings.Builder, args map[string]any) error {
	return writeFullName(builder, ViewNameParamName, args)
}

func writeFullName(builder *strings.Builder, nameParam string, args map[string]any) error {
	name, err := getStringParam(args, nameParam, true)
	if err != nil {
		return err
	}
	err = writeDatabaseNameCond(builder, args)
	if err != nil {
		return err
	}
	builder.WriteByte('`')
	builder.WriteString(name)
	builder.WriteByte('`')
	return nil
}

func writeDatabaseNameCond(builder *strings.Builder, args map[string]any) error {
	database, err := getStringParam(args, DatabaseParamName, false)
	if err != nil {
		return err
	}
	if database == "" {
		return nil
	}
	builder.WriteByte('`')
	builder.WriteString(database)
	builder.WriteString("`.")
	return nil
}

func writeLikePatternCond(builder *strings.Builder, args map[string]any) error {
	likePattern, err := getStringParam(args, LikePatternParamName, false)
	if err != nil {
		return err
	}
	if likePattern == "" {
		return nil
	}
	builder.WriteString(" LIKE '")
	builder.WriteString(likePattern)
	builder.WriteByte('\'')
	return nil
}

func getStringParam(args map[string]any, param string, required bool) (string, error) {
	arg, ok := args[param]
	if !ok {
		if required {
			return "", fmt.Errorf("%s parameter is required", param)
		}
		return "", nil
	}
	argStr, ok := arg.(string)
	if !ok {
		return "", fmt.Errorf("%s parameter must be a string", param)
	}
	argStr = strings.TrimSpace(argStr)
	if required && argStr == "" {
		return "", fmt.Errorf("%s parameter is required and cannot be empty", param)
	}
	return argStr, nil
}

func getIntParam(args map[string]any, param string, required bool) (string, error) {
	arg, ok := args[param]
	if !ok {
		if required {
			return "", fmt.Errorf("%s parameter is required", param)
		}
		return "", nil
	}
	var argNum string
	switch v := arg.(type) {
	case int:
		argNum = strconv.Itoa(v)
	case float64:
		argNum = strconv.Itoa(int(v))
	case string:
		_, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return "", fmt.Errorf("%s parameter can not parse to int, val: %s", param, v)
		}
		argNum = v
	default:
		return "", fmt.Errorf("%s parameter must be a number, val: %v", param, v)
	}
	return argNum, nil
}

func collectParamUsage(param string) (required, optional []string) {
	for meta, rule := range showRules {
		for _, p := range rule.RequiredParams {
			if p == param {
				required = append(required, meta)
			}
		}
		for _, p := range rule.OptionalParams {
			if p == param {
				optional = append(optional, meta)
			}
		}
	}
	sort.Strings(required)
	sort.Strings(optional)
	return
}

func buildParamDescription(
	requiredIn []string,
	optionalIn []string,
	extra string,
) string {
	desc := extra

	if len(requiredIn) > 0 {
		desc += " REQUIRED for: " + strings.Join(requiredIn, ", ") + "."
	}
	if len(optionalIn) > 0 {
		desc += " OPTIONAL for: " + strings.Join(optionalIn, ", ") + "."
	}
	//desc += " IGNORED for all other SHOW statements."

	return desc
}

func generateShowToolRowsParamOption(
	desc string,
) mcp.ToolOption {
	var recommendedIn []string
	for meta, rule := range showRules {
		if rule.RecommendedRows {
			recommendedIn = append(recommendedIn, meta)
		}
	}
	sort.Strings(recommendedIn)
	if len(recommendedIn) > 0 {
		desc += " REQUIRED for: " + strings.Join(recommendedIn, ", ") + "."
	}
	return mcp.WithNumber(MaxRowsParamName, mcp.Description(desc))
}

func generateShowToolStringParamOption(param string, desc string) mcp.ToolOption {
	required, optional := collectParamUsage(param)
	return mcp.WithString(
		param,
		mcp.Description(
			buildParamDescription(
				required,
				optional,
				desc,
			),
		),
	)
}

func generateShowToolEnumParamOption(param string, desc string, enumItems []string) mcp.ToolOption {
	required, optional := collectParamUsage(param)
	return mcp.WithString(
		param,
		mcp.Description(
			buildParamDescription(
				required,
				optional,
				desc,
			),
		),
		mcp.WithStringEnumItems(enumItems),
	)
}

func generateShowToolNumberParamOption(param string, desc string) mcp.ToolOption {
	required, optional := collectParamUsage(param)
	return mcp.WithNumber(
		param,
		mcp.Description(
			buildParamDescription(
				required,
				optional,
				desc,
			),
		),
	)
}

func isSimpleShowCommand(rule ShowRule) bool {
	return len(rule.RequiredParams) == 0 && len(rule.OptionalParams) == 0
}

func handleShowTool(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := request.GetArguments()
	metadataItem, ok := args[MetadataParamName]
	if !ok {
		return mcp.NewToolResultError("show command requires metadata argument"), nil
	}
	command, ok := metadataItem.(string)
	if !ok {
		return mcp.NewToolResultError("metadata argument must be a string"), nil
	}
	showRule, ok := showRules[command]
	if !ok {
		return mcp.NewToolResultError("unsupported show metadata item: " + command), nil
	}
	for _, param := range showRule.RequiredParams {
		if _, ok := args[param]; !ok {
			return mcp.NewToolResultError("missing required parameter '" + param + "' for show " + command), nil
		}
	}
	maxrows := -1
	var err error
	if showRule.RecommendedRows {
		maxrows, err = request.RequireInt(MaxRowsParamName)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
	}
	// simple SHOW command
	var sql string
	if isSimpleShowCommand(showRule) {
		sql = fmt.Sprintf("SHOW %s", command)
	} else {
		// complex SHOW command with parameters
		sql, err = showRule.GenerateSql(args)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
	}
	result, err := db.HandleQuery(sql, maxrows)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(result), nil
}

var showableMetadataList []string

func init() {
	for key, rule := range showRules {
		// check if the show rule is valid
		isSimple := isSimpleShowCommand(rule)
		hasGen := rule.GenerateSql != nil
		if hasGen == isSimple {
			if isSimple {
				panic(fmt.Sprintf("invalid show rule for %s: simple show command should not have GenerateSql function", key))
			}
			panic(fmt.Sprintf("invalid show rule for %s: complex show command must have GenerateSql function", key))
		}
		showableMetadataList = append(showableMetadataList, key)
	}
	sort.Strings(showableMetadataList)
}
