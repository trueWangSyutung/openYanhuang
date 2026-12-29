package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pganalyze/pg_query_go/v6"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/repository"
	"google.golang.org/protobuf/encoding/protojson"
)

// AnalyticsService 受控 SQL 分析查询服务
type AnalyticsService interface {
	Query(ctx context.Context, req SQLQueryRequest) (*SQLQueryResult, error)
	Funnel(ctx context.Context, req FunnelRequest) (*FunnelResult, error)
	Retention(ctx context.Context, req RetentionRequest) (*RetentionResult, error)
	EventProperties(ctx context.Context, req EventPropertyRequest) (*EventPropertyResult, error)
	Export(ctx context.Context, req ExportRequest) (*ExportResult, error)
	ExportCSV(result *ExportResult) ([]byte, error)
}

type SQLQueryRequest struct {
	SQL   string
	Limit int
}

type SQLQueryResult struct {
	Columns   []string         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	RowCount  int              `json:"row_count"`
	Limit     int              `json:"limit"`
	Duration  string           `json:"duration"`
	Cached    bool             `json:"cached"`
	Truncated bool             `json:"truncated"`
}

type analyticsService struct {
	db    *sql.DB
	repo  *repository.Repository
	cache *cacheAdapter
	cfg   *analyticsConfig
}

type analyticsConfig struct {
	MaxRows        int
	TimeoutSeconds int
	CacheTTL       int
}

type cacheAdapter struct {
	enabled bool
	get     func(context.Context, string, any) bool
	set     func(context.Context, string, any, time.Duration)
}

func NewAnalyticsService(repo *repository.Repository, db *sql.DB, cfg *analyticsConfig, cache *cacheAdapter) AnalyticsService {
	return &analyticsService{repo: repo, db: db, cfg: cfg, cache: cache}
}

func newCacheAdapter(c *cache.Cache) *cacheAdapter {
	if c == nil || !c.Enabled() {
		return &cacheAdapter{}
	}
	return &cacheAdapter{
		enabled: true,
		get:     c.GetJSON,
		set:     c.SetJSON,
	}
}

var allowedAnalyticsTables = map[string]bool{
	"devices":                   true,
	"device_events":             true,
	"experiment_metric_reports": true,
	"device_dimension_stats":    true,
	"analytics_device_daily":    true,
	"analytics_event_daily":     true,
	"apps":                      true,
	"projects":                  true,
	"experiments":               true,
	"variants":                  true,
}

func (s *analyticsService) Query(ctx context.Context, req SQLQueryRequest) (*SQLQueryResult, error) {
	if s.db == nil {
		return nil, fmt.Errorf("%w: analytics database is not configured", ErrForbidden)
	}
	query, err := sanitizeAnalyticsSQL(req.SQL, req.Limit, s.cfg.MaxRows)
	if err != nil {
		return nil, err
	}
	cacheKey := analyticsCacheKey(query.sql, query.limit)
	if s.cache != nil && s.cache.enabled {
		var cached SQLQueryResult
		if s.cache.get(ctx, cacheKey, &cached) {
			cached.Cached = true
			return &cached, nil
		}
	}

	timeout := time.Duration(s.cfg.TimeoutSeconds) * time.Second
	queryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tx, err := s.db.BeginTx(queryCtx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(queryCtx, fmt.Sprintf("SET LOCAL statement_timeout = %d", timeout.Milliseconds())); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(queryCtx, query.sql)
	if err != nil {
		return nil, mapQueryError(err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := &SQLQueryResult{Columns: columns, Rows: []map[string]any{}, Limit: query.limit}
	for rows.Next() {
		if len(result.Rows) >= query.limit {
			result.Truncated = true
			break
		}
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(columns))
		for i, column := range columns {
			row[column] = normalizeSQLValue(values[i])
		}
		result.Rows = append(result.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result.RowCount = len(result.Rows)
	result.Duration = "completed"
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if s.cache != nil && s.cache.enabled {
		s.cache.set(ctx, cacheKey, result, time.Duration(s.cfg.CacheTTL)*time.Second)
	}
	return result, nil
}

type safeQuery struct {
	sql   string
	limit int
}

func sanitizeAnalyticsSQL(raw string, requestedLimit, maxLimit int) (safeQuery, error) {
	sqlText := strings.TrimSpace(raw)
	sqlText = strings.TrimRight(sqlText, ";")
	if sqlText == "" {
		return safeQuery{}, fmt.Errorf("%w: sql is required", ErrInvalidParam)
	}
	limit := requestedLimit
	if limit <= 0 {
		limit = 1000
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	parseResult, err := pg_query.Parse(sqlText)
	if err != nil {
		return safeQuery{}, fmt.Errorf("%w: SQL parse failed", ErrInvalidParam)
	}
	if len(parseResult.Stmts) != 1 {
		return safeQuery{}, fmt.Errorf("%w: only one SELECT statement is allowed", ErrInvalidParam)
	}
	payload, err := protojson.Marshal(parseResult)
	if err != nil {
		return safeQuery{}, err
	}
	var tree map[string]any
	if err := json.Unmarshal(payload, &tree); err != nil {
		return safeQuery{}, err
	}
	stmts, ok := tree["stmts"].([]any)
	if !ok || len(stmts) != 1 {
		return safeQuery{}, fmt.Errorf("%w: unsupported SQL structure", ErrInvalidParam)
	}
	root, ok := stmts[0].(map[string]any)
	if !ok {
		return safeQuery{}, fmt.Errorf("%w: unsupported SQL structure", ErrInvalidParam)
	}
	statement, ok := root["stmt"].(map[string]any)
	if !ok {
		return safeQuery{}, fmt.Errorf("%w: statement node missing", ErrInvalidParam)
	}
	if len(statement) != 1 {
		return safeQuery{}, fmt.Errorf("%w: only SELECT statements are allowed", ErrInvalidParam)
	}
	if _, ok := statement["SelectStmt"]; !ok {
		return safeQuery{}, fmt.Errorf("%w: only SELECT statements are allowed", ErrInvalidParam)
	}
	if err := inspectAnalyticsAST(statement); err != nil {
		return safeQuery{}, err
	}
	return safeQuery{
		sql:   fmt.Sprintf("SELECT * FROM (%s) AS yanhuang_analytics_query LIMIT %d", sqlText, limit),
		limit: limit,
	}, nil
}

func inspectAnalyticsAST(node any) error {
	switch typed := node.(type) {
	case map[string]any:
		for key, value := range typed {
			if isForbiddenASTKey(key) {
				return fmt.Errorf("%w: SQL feature %s is not allowed", ErrInvalidParam, key)
			}
			if key == "RangeVar" {
				table := firstStringValue(value, "relname")
				if table == "" {
					return fmt.Errorf("%w: unresolved table reference", ErrInvalidParam)
				}
				lower := strings.ToLower(table)
				if !allowedAnalyticsTables[lower] {
					return fmt.Errorf("%w: table %q is not allowed", ErrForbidden, table)
				}
			}
			if key == "funcname" {
				if containsDangerousFunction(value) {
					return fmt.Errorf("%w: function call is not allowed", ErrForbidden)
				}
			}
			if err := inspectAnalyticsAST(value); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range typed {
			if err := inspectAnalyticsAST(item); err != nil {
				return err
			}
		}
	}
	return nil
}

func isForbiddenASTKey(key string) bool {
	switch key {
	case "CopyStmt", "InsertStmt", "UpdateStmt", "DeleteStmt", "CreateStmt", "CreateTableAs",
		"DropStmt", "AlterTableStmt", "TransactionStmt", "VariableSetStmt", "VariableShowStmt",
		"LockStmt", "GrantStmt", "ClosePortalStmt", "FetchStmt", "DoStmt", "CallStmt",
		"withClause", "intoClause", "lockingClause":
		return true
	default:
		return false
	}
}

func firstStringValue(value any, key string) string {
	object, ok := value.(map[string]any)
	if !ok {
		return ""
	}
	raw, ok := object[key].(string)
	if !ok {
		return ""
	}
	return raw
}

func containsDangerousFunction(value any) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	var names []string
	for _, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if str, ok := object["String"].(map[string]any); ok {
			if name, ok := str["sval"].(string); ok {
				names = append(names, strings.ToLower(name))
			}
		}
	}
	joined := strings.Join(names, ".")
	for _, forbidden := range []string{"pg_", "lo_import", "lo_export", "dblink", "pg_sleep", "query_to_xml"} {
		if strings.Contains(joined, forbidden) {
			return true
		}
	}
	return false
}

func analyticsCacheKey(query string, limit int) string {
	hash := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", limit, query)))
	return "yanhuang:analytics:" + hex.EncodeToString(hash[:])
}

func normalizeSQLValue(value any) any {
	if raw, ok := value.([]byte); ok {
		return string(raw)
	}
	return value
}

func mapQueryError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%w: analytics query timed out", ErrInvalidParam)
	default:
		return fmt.Errorf("%w: analytics query failed", ErrInvalidParam)
	}
}
