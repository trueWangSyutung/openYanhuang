package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/ai"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

var aiQuestionUUIDPattern = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func (s *aiService) GenerateNL2SQL(ctx context.Context, req AINL2SQLRequest, userID uuid.UUID) (*AINL2SQLProposal, error) {
	if !s.cfg.AI.NL2SQLEnabled {
		return nil, fmt.Errorf("%w: NL2SQL is disabled", ErrForbidden)
	}
	if strings.TrimSpace(req.Question) == "" || len(req.Question) > 1000 {
		return nil, fmt.Errorf("%w: question is required and must be at most 1000 characters", ErrInvalidParam)
	}
	var project model.Project
	if err := s.repo.DB().First(&project, "id = ?", req.ProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	schema, err := s.schemaForQuestion(req.Question)
	if err != nil {
		return nil, err
	}
	system := s.nl2sqlSystemPrompt(schema, req.Environment)
	messages := []ai.ChatMessage{
		{Role: "system", Content: system},
	}
	for _, sample := range nl2sqlFewShots {
		messages = append(messages, ai.ChatMessage{Role: "user", Content: sample.Question}, ai.ChatMessage{Role: "assistant", Content: sample.Answer})
	}
	messages = append(messages, ai.ChatMessage{Role: "user", Content: req.Question})
	result, err := s.callChat(ctx, "nl2sql", userID, &req.ProjectID, uuid.Nil, messages, true)
	if err != nil {
		return nil, err
	}
	proposal, parseErr := parseNL2SQLProposal(result.Content)
	if parseErr != nil {
		retryMessages := append(messages, ai.ChatMessage{Role: "assistant", Content: result.Content}, ai.ChatMessage{Role: "user", Content: "上一次输出不是合法 JSON。请只输出 {\"sql\":\"...\",\"explanation\":\"...\"} 或 {\"clarify\":\"...\"}。"})
		retry, retryErr := s.callChat(ctx, "nl2sql", userID, &req.ProjectID, uuid.Nil, retryMessages, true)
		if retryErr != nil {
			return nil, retryErr
		}
		proposal, parseErr = parseNL2SQLProposal(retry.Content)
		if parseErr != nil {
			return nil, parseErr
		}
		result = retry
	}
	proposal.ProjectID = req.ProjectID
	proposal.Environment = req.Environment
	proposal.Question = req.Question
	proposal.EstTokens = result.PromptTokens + result.OutputTokens
	if proposal.Clarify != "" {
		return proposal, nil
	}
	if reason := s.validateGeneratedSQL(proposal.SQL, req.ProjectID, req.Environment); reason != "" {
		proposal.Blocked = true
		proposal.BlockReason = reason
	}
	return proposal, nil
}

func (s *aiService) ExecuteNL2SQL(ctx context.Context, req AINL2SQLExecuteRequest, userID uuid.UUID) (*AINL2SQLExecuteResult, error) {
	if !s.cfg.AI.NL2SQLEnabled {
		return nil, fmt.Errorf("%w: NL2SQL is disabled", ErrForbidden)
	}
	if s.analytics == nil {
		return nil, fmt.Errorf("%w: analytics service is unavailable", ErrForbidden)
	}
	var project model.Project
	if err := s.repo.DB().First(&project, "id = ?", req.ProjectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !strings.Contains(req.SQL, "{project_id}") {
		return &AINL2SQLExecuteResult{Blocked: true, BlockReason: "SQL must contain server-injected {project_id} filter"},
			nil
	}
	sqlWithProject := strings.ReplaceAll(req.SQL, "{project_id}", "'"+req.ProjectID.String()+"'")
	if req.Environment != "" {
		if strings.Contains(sqlWithProject, "{environment}") {
			sqlWithProject = strings.ReplaceAll(sqlWithProject, "{environment}", "'"+strings.ReplaceAll(req.Environment, "'", "''")+"'")
		}
	} else {
		sqlWithProject = strings.ReplaceAll(sqlWithProject, "{environment}", "''")
	}
	if strings.ContainsAny(sqlWithProject, "{}") {
		return &AINL2SQLExecuteResult{Blocked: true, BlockReason: "SQL contains unresolved placeholders"}, nil
	}
	if reason := validateNL2SQLSafety(sqlWithProject, req.ProjectID); reason != "" {
		return &AINL2SQLExecuteResult{Blocked: true, BlockReason: reason}, nil
	}
	queryResult, err := s.analytics.Query(ctx, SQLQueryRequest{SQL: sqlWithProject, Limit: 1000})
	if err != nil {
		if errors.Is(err, ErrInvalidParam) || errors.Is(err, ErrForbidden) {
			return &AINL2SQLExecuteResult{Blocked: true, BlockReason: err.Error()}, nil
		}
		return nil, err
	}
	s.recordUsage(userID, &req.ProjectID, "nl2sql_execute", "sql", 0, 0, 0, "ok", "")
	return &AINL2SQLExecuteResult{
		SQL: sqlWithProject, Explanation: req.Explanation, Result: queryResult,
	}, nil
}

func (s *aiService) validateGeneratedSQL(sqlText string, projectID uuid.UUID, environment string) string {
	if strings.TrimSpace(sqlText) == "" {
		return "model did not return SQL"
	}
	if !strings.Contains(sqlText, "{project_id}") {
		return "SQL must reference {project_id} placeholder for tenant isolation"
	}
	if strings.Contains(strings.ToLower(sqlText), "limit ") == false {
		return "SQL must include a bounded result limit"
	}
	if strings.Contains(strings.ToLower(sqlText), "device_events") || strings.Contains(strings.ToLower(sqlText), "experiment_metric_reports") {
		lower := strings.ToLower(sqlText)
		if !strings.Contains(lower, "event_time") && !strings.Contains(lower, "reported_at") {
			return "event/metric SQL must include a time range on event_time or reported_at"
		}
	}
	probe := strings.ReplaceAll(sqlText, "{project_id}", "'"+projectID.String()+"'")
	probe = strings.ReplaceAll(probe, "{environment}", "'"+strings.ReplaceAll(environment, "'", "''")+"'")
	if _, err := sanitizeAnalyticsSQL(probe, 1000, s.cfg.Analytics.MaxRows); err != nil {
		return err.Error()
	}
	return ""
}

func validateNL2SQLSafety(sqlText string, projectID uuid.UUID) string {
	if !strings.Contains(sqlText, "'"+projectID.String()+"'") {
		return "SQL is missing the project_id filter"
	}
	if validateAnalyticsTimeScope(sqlText) != "" {
		return validateAnalyticsTimeScope(sqlText)
	}
	if _, err := sanitizeAnalyticsSQL(sqlText, 1000, 1000); err != nil {
		return err.Error()
	}
	return ""
}

func validateAnalyticsTimeScope(sqlText string) string {
	lower := strings.ToLower(sqlText)
	if !strings.Contains(lower, "device_events") && !strings.Contains(lower, "experiment_metric_reports") {
		return ""
	}
	if !strings.Contains(lower, "event_time") && !strings.Contains(lower, "reported_at") {
		return "event/metric query must filter on event_time or reported_at"
	}
	if !strings.Contains(lower, "interval") && !strings.Contains(lower, ">=") && !strings.Contains(lower, "between") {
		return "event/metric query must include a bounded time range"
	}
	return ""
}

type nl2sqlResponse struct {
	SQL         string `json:"sql"`
	Explanation string `json:"explanation"`
	Clarify     string `json:"clarify"`
}

func parseNL2SQLProposal(content string) (*AINL2SQLProposal, error) {
	object, err := ai.ExtractJSONObject(content)
	if err != nil {
		return nil, err
	}
	var parsed nl2sqlResponse
	if err := json.Unmarshal([]byte(object), &parsed); err != nil {
		return nil, fmt.Errorf("%w: invalid NL2SQL JSON", ErrInvalidParam)
	}
	return &AINL2SQLProposal{SQL: strings.TrimSpace(parsed.SQL), Explanation: strings.TrimSpace(parsed.Explanation), Clarify: strings.TrimSpace(parsed.Clarify)}, nil
}

func (s *aiService) nl2sqlSystemPrompt(schema, environment string) string {
	return fmt.Sprintf(`你是 YanHuang 云配置平台的分析 SQL 助手。只生成 PostgreSQL 只读查询，不生成任何写操作。
可用表与列：
%s

规则：
1. 只能查询上述表，且只能生成单条 SELECT，禁止 DDL/DML、CTE、事务、锁、COPY、INTO。
2. 所有面向项目的数据必须包含 project_id = {project_id}，不要自行填写 UUID。
3. device_events / experiment_metric_reports 必须带时间范围，例如 event_time >= now() - interval '7 days'。
4. JSON 属性使用 payload->'properties'->>'key'。
5. 结果必须包含 LIMIT（建议 100 到 1000）。
6. 环境过滤可用 {environment} 占位符，但当值为空时会造成 environment = ''，可省略或仅在需要时使用。
7. 只输出 JSON：{"sql":"...","explanation":"..."}；信息不足时输出 {"clarify":"缺少什么信息"}。
当前环境：%s`, schema, environment)
}

var nl2sqlFewShots = []struct {
	Question string
	Answer   string
}{
	{
		Question: "最近7天各制造商设备数",
		Answer:   `{"sql":"SELECT manufacturer, COUNT(*) AS devices FROM devices WHERE project_id = {project_id} GROUP BY manufacturer ORDER BY devices DESC LIMIT 100","explanation":"按制造商聚合设备数量"}`,
	},
	{
		Question: "最近7天各事件名事件量",
		Answer:   `{"sql":"SELECT event_name, COUNT(*) AS events FROM device_events WHERE project_id = {project_id} AND event_time >= now() - interval '7 days' GROUP BY event_name ORDER BY events DESC LIMIT 100","explanation":"统计最近7天各事件名的事件量"}`,
	},
	{
		Question: "最近7天各指标均值",
		Answer:   `{"sql":"SELECT metric_name, AVG(value) AS mean_value FROM experiment_metric_reports WHERE project_id = {project_id} AND reported_at >= now() - interval '7 days' GROUP BY metric_name ORDER BY mean_value DESC LIMIT 100","explanation":"按指标计算均值"}`,
	},
}

func (s *aiService) schemaForQuestion(question string) (string, error) {
	full, err := s.schemaText()
	if err != nil {
		return "", err
	}
	lowerQuestion := strings.ToLower(question)
	keywords := map[string][]string{
		"devices":                   {"设备", "device", "型号", "厂商", "制造商", "品牌", "rom", "系统"},
		"device_events":             {"事件", "埋点", "event", "趋势", "活跃", "支付"},
		"experiment_metric_reports": {"实验", "指标", "变体", "variant", "metric", "ab"},
	}
	lines := strings.Split(full, "\n")
	selected := make([]string, 0, len(lines))
	for _, line := range lines {
		if !strings.HasPrefix(line, "TABLE ") {
			continue
		}
		table := strings.Fields(line)[1]
		include := false
		for _, keyword := range keywords[table] {
			if strings.Contains(lowerQuestion, keyword) {
				include = true
				break
			}
		}
		if include {
			selected = append(selected, line)
		}
	}
	if len(selected) == 0 {
		selected = []string{full}
	}
	result := strings.Join(selected, "\n")
	if len(result) > 6000 {
		result = result[:6000]
	}
	return result, nil
}

func (s *aiService) schemaText() (string, error) {
	s.schemaMu.RLock()
	if s.schemaCache != "" && time.Since(s.schemaCachedAt) < time.Duration(s.cfg.AI.SchemaCacheTTL)*time.Second {
		cached := s.schemaCache
		s.schemaMu.RUnlock()
		return cached, nil
	}
	s.schemaMu.RUnlock()

	tables := analyticsTableList()
	placeholders := make([]string, len(tables))
	for i := range tables {
		placeholders[i] = "?"
	}
	query := fmt.Sprintf(`
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema = 'public' AND table_name IN (%s)
ORDER BY table_name, ordinal_position`, strings.Join(placeholders, ","))
	rows, err := s.repo.DB().Raw(query, tablesToArgs(tables)...).Rows()
	if err != nil {
		return "", err
	}
	defer rows.Close()
	grouped := map[string][]string{}
	order := make([]string, 0)
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return "", err
		}
		if _, exists := grouped[table]; !exists {
			order = append(order, table)
		}
		grouped[table] = append(grouped[table], column)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	lines := make([]string, 0, len(order))
	for _, table := range order {
		columns := grouped[table]
		if len(columns) > 24 {
			columns = columns[:24]
		}
		lines = append(lines, "TABLE "+table+"("+strings.Join(columns, ", ")+")")
	}
	text := strings.Join(lines, "\n")
	s.schemaMu.Lock()
	s.schemaCache = text
	s.schemaCachedAt = time.Now()
	s.schemaMu.Unlock()
	return text, nil
}

func analyticsTableList() []string {
	list := make([]string, 0, len(allowedAnalyticsTables))
	for table := range allowedAnalyticsTables {
		list = append(list, table)
	}
	return list
}

func tablesToArgs(tables []string) []interface{} {
	args := make([]interface{}, len(tables))
	for i, table := range tables {
		args[i] = table
	}
	return args
}
