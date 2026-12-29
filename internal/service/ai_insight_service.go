package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/ai"
)

var configKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

func (s *aiService) ExperimentInsight(ctx context.Context, experimentID, userID uuid.UUID) (*AIInsightResult, error) {
	if !s.cfg.AI.InsightEnabled {
		return nil, fmt.Errorf("%w: AI insight is disabled", ErrForbidden)
	}
	experiment, err := s.repo.Experiment.GetByID(experimentID)
	if err != nil {
		return nil, err
	}
	dashboard, err := s.metrics.Dashboard(experimentID, nil, nil, 0.95)
	if err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(dashboard)
	messages := []ai.ChatMessage{
		{Role: "system", Content: "你是 AB 实验分析助手。根据给定的统计结果，用中文 Markdown 输出：1) 核心结论；2) 置信区间与校正后 p 值解读；3) 贝叶斯胜出概率含义；4) 是否建议上线或继续观察；5) 风险提示。不要编造未提供的数据。"},
		{Role: "user", Content: fmt.Sprintf("实验 %s（状态 %s）的 95%% 置信水平统计结果：\n%s", experiment.Name, experiment.Status, string(payload))},
	}
	result, err := s.callChat(ctx, "insight", userID, &experiment.ProjectID, uuid.Nil, messages, false)
	if err != nil {
		return localExperimentInsight(dashboard, err), nil
	}
	return &AIInsightResult{
		Markdown: result.Content, Model: result.Model,
		PromptTokens: result.PromptTokens, OutputTokens: result.OutputTokens,
		TotalTokens: result.PromptTokens + result.OutputTokens,
	}, nil
}

func localExperimentInsight(dashboard *ExperimentMetricDashboard, cause error) *AIInsightResult {
	var builder strings.Builder
	builder.WriteString("### 本地规则解读（AI Provider 不可用，已降级）\n\n")
	builder.WriteString(fmt.Sprintf("> AI Provider 调用失败：%s\n\n", cause.Error()))
	for _, metric := range dashboard.Metrics {
		builder.WriteString(fmt.Sprintf("- **%s**：%s\n", metric.MetricName, metric.Recommendation))
		for _, variant := range metric.Variants {
			if variant.IsControl {
				continue
			}
			builder.WriteString(fmt.Sprintf("  - %s：提升 %.2f%%，95%% CI [%.4f, %.4f]，校正后 p=%.6f，贝叶斯胜出概率 %.2f%%\n",
				variant.VariantName, variant.Lift, variant.CILower, variant.CIUpper, variant.AdjustedPValue, variant.BayesianWinProb))
		}
	}
	return &AIInsightResult{Markdown: builder.String(), Fallback: true}
}

func (s *aiService) ApprovalSummary(ctx context.Context, ticketID, userID uuid.UUID) (*AIInsightResult, error) {
	ticket, err := s.approval.GetTicketByID(ticketID)
	if err != nil {
		return nil, err
	}
	diffs, err := s.approval.FieldDiff(ticketID)
	if err != nil {
		return nil, err
	}
	diffJSON, _ := json.Marshal(diffs)
	messages := []ai.ChatMessage{
		{Role: "system", Content: "你是配置变更审批助手。根据审批单和字段级 diff，用中文 Markdown 输出：变更摘要、影响范围、风险提示、建议。不要编造未提供的数据。"},
		{Role: "user", Content: fmt.Sprintf("审批类型：%s\n环境：%s\n提交原因：%s\n优先级：%s\n字段差异：\n%s", ticket.Type, ticket.Environment, ticket.SubmitReason, ticket.Priority, string(diffJSON))},
	}
	result, err := s.callChat(ctx, "summary", userID, &ticket.ProjectID, uuid.Nil, messages, false)
	if err != nil {
		return localApprovalSummary(ticketID, diffs, err), nil
	}
	return &AIInsightResult{
		Markdown: result.Content, Model: result.Model,
		PromptTokens: result.PromptTokens, OutputTokens: result.OutputTokens,
		TotalTokens: result.PromptTokens + result.OutputTokens,
	}, nil
}

func localApprovalSummary(ticketID uuid.UUID, diffs []ApprovalFieldDiff, cause error) *AIInsightResult {
	var builder strings.Builder
	builder.WriteString("### 本地规则摘要（AI Provider 不可用，已降级）\n\n")
	builder.WriteString(fmt.Sprintf("> AI Provider 调用失败：%s\n\n", cause.Error()))
	builder.WriteString(fmt.Sprintf("共 %d 个字段发生变化：\n\n", len(diffs)))
	for _, diff := range diffs {
		builder.WriteString(fmt.Sprintf("- `%s`：%s → %s\n", diff.Field, diff.Before, diff.After))
	}
	return &AIInsightResult{Markdown: builder.String(), Fallback: true}
}

func (s *aiService) ConfigProposal(ctx context.Context, req AIConfigProposalRequest, userID uuid.UUID) (*AIConfigProposal, error) {
	if !s.cfg.AI.ProposalEnabled {
		return nil, fmt.Errorf("%w: AI config proposal is disabled", ErrForbidden)
	}
	group, err := s.repo.ConfigGroup.GetByID(req.GroupID)
	if err != nil {
		return nil, err
	}
	if group.ProjectID != req.ProjectID {
		return nil, fmt.Errorf("%w: config group does not belong to project", ErrInvalidParam)
	}
	var items []struct {
		Key       string
		ValueType string
	}
	_ = s.repo.DB().Model(&modelConfigItem{}).Select("key, value_type").Where("group_id = ?", req.GroupID).Find(&items).Error
	existing, _ := json.Marshal(items)
	messages := []ai.ChatMessage{
		{Role: "system", Content: "你是配置助手。根据用户需求生成配置草稿提案，只输出 JSON：{\"action\":\"create|update\",\"key\":\"...\",\"value_type\":\"string|number|boolean\",\"default_value\":\"...\",\"description\":\"...\",\"strategy\":{},\"rationale\":\"...\"}。key 只能包含字母数字下划线点，不得生成真实密钥。"},
		{Role: "user", Content: fmt.Sprintf("配置组合：%s\n已有配置项：%s\n用户需求：%s", group.Name, string(existing), req.Instruction)},
	}
	result, err := s.callChat(ctx, "proposal", userID, &req.ProjectID, uuid.Nil, messages, true)
	if err != nil {
		return nil, err
	}
	object, err := ai.ExtractJSONObject(result.Content)
	if err != nil {
		return nil, err
	}
	var proposal AIConfigProposal
	if err := json.Unmarshal([]byte(object), &proposal); err != nil {
		return nil, fmt.Errorf("%w: invalid config proposal JSON", ErrInvalidParam)
	}
	if !configKeyPattern.MatchString(proposal.Key) {
		return nil, fmt.Errorf("%w: generated config key is invalid", ErrInvalidParam)
	}
	if proposal.Action != "create" && proposal.Action != "update" {
		proposal.Action = "create"
	}
	if proposal.ValueType != "string" && proposal.ValueType != "number" && proposal.ValueType != "boolean" {
		proposal.ValueType = "string"
	}
	proposal.Raw = object
	return &proposal, nil
}

// modelConfigItem avoids importing model in the lightweight struct above.
type modelConfigItem struct {
	Key       string `gorm:"column:key"`
	ValueType string `gorm:"column:value_type"`
}

func (t modelConfigItem) TableName() string { return "config_items" }

func (s *aiService) EvaluateGolden(ctx context.Context, userID uuid.UUID) (*AIGoldenResult, error) {
	cases, err := ai.GoldenCases()
	if err != nil {
		return nil, err
	}
	schema, err := s.schemaText()
	if err != nil {
		return nil, err
	}
	result := &AIGoldenResult{Total: len(cases), Cases: make([]AIGoldenCaseResult, 0, len(cases))}
	for _, item := range cases {
		caseResult := AIGoldenCaseResult{ID: item.ID, Question: item.Question}
		proposal, err := s.evaluateOneGolden(ctx, userID, schema, item)
		if err != nil {
			caseResult.Reason = err.Error()
		} else if reason := s.validateGeneratedSQL(proposal.SQL, uuid.MustParse("11111111-1111-4111-8111-111111111111"), ""); reason != "" {
			caseResult.Reason = reason
			caseResult.SQL = proposal.SQL
		} else {
			caseResult.SQL = proposal.SQL
			caseResult.Passed = true
			for _, table := range item.Tables {
				if !strings.Contains(strings.ToLower(proposal.SQL), strings.ToLower(table)) {
					caseResult.Passed = false
					caseResult.Reason = "missing expected table " + table
					break
				}
			}
		}
		if caseResult.Passed {
			result.Passed++
		}
		result.Cases = append(result.Cases, caseResult)
	}
	if result.Total > 0 {
		result.Rate = roundFloat(float64(result.Passed) / float64(result.Total) * 100)
	}
	result.Model = s.cfg.AI.Model
	return result, nil
}

func (s *aiService) evaluateOneGolden(ctx context.Context, userID uuid.UUID, schema string, item ai.GoldenCase) (*AINL2SQLProposal, error) {
	messages := []ai.ChatMessage{
		{Role: "system", Content: s.nl2sqlSystemPrompt(schema, "")},
		{Role: "user", Content: item.Question},
	}
	result, err := s.callChat(ctx, "golden_eval", userID, nil, uuid.Nil, messages, true)
	if err != nil {
		return nil, err
	}
	return parseNL2SQLProposal(result.Content)
}
