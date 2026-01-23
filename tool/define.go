package tool

// common parameter names
const (
	MaxRowsParamName = "max_rows"
)

// show parameter names
const (
	MetadataParamName      = "metadata"
	DatabaseParamName      = "database"
	TableParamName         = "table"
	XnodeTypeParamName     = "xnode_type"
	LikePatternParamName   = "like_pattern"
	ViewNameParamName      = "view_name"
	RSMANameParamName      = "rsma_name"
	DNodeIDParamName       = "dnode_id"
	TransactionIDParamName = "transaction_id"
	CompactIDParamName     = "compact_id"
	ScanIDParamName        = "scan_id"
	RetentionIDParamName   = "retention_id"
	TagListParamName       = "tag_list"
)

const MaxQueryLength = 1024 * 1024 // 1 MB
const DefaultMaxRows = 500

const (
	QuerySQLParamName = "query"
)
