package service

import (
	"time"

	"github.com/google/uuid"
)

type AIStatus struct {
	Enabled        bool     `json:"enabled"`
	Provider       string   `json:"provider"`
	Model          string   `json:"model"`
	Scenes         []string `json:"scenes"`
	DailyBudget    int64    `json:"global_daily_token_budget"`
	ProjectDaily   int64    `json:"project_daily_token_budget"`
	ProjectMonthly int64    `json:"project_monthly_token_budget"`
	RatePerHour    int      `json:"rate_limit_per_hour"`
}

type AIModelInput struct {
	Name        string   `json:"name" binding:"required"`
	Provider    string   `json:"provider"`
	BaseURL     string   `json:"base_url" binding:"required"`
	Model       string   `json:"model" binding:"required"`
	APIKey      *string  `json:"api_key"`
	Temperature *float64 `json:"temperature"`
	MaxTokens   *int     `json:"max_tokens"`
	Enabled     *bool    `json:"enabled"`
	IsDefault   bool     `json:"is_default"`
}

type AITestResult struct {
	OK        bool   `json:"ok"`
	Model     string `json:"model"`
	LatencyMs int64  `json:"latency_ms"`
	Message   string `json:"message"`
}

type AIUsageSummaryItem struct {
	Scene            string  `json:"scene"`
	Model            string  `json:"model"`
	Calls            int64   `json:"calls"`
	Errors           int64   `json:"errors"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
}

type AIUsageDailyItem struct {
	Date        string `json:"date"`
	Calls       int64  `json:"calls"`
	TotalTokens int64  `json:"total_tokens"`
}

type AIUsageProjectItem struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Calls       int64     `json:"calls"`
	TotalTokens int64     `json:"total_tokens"`
}

type AIUsageStats struct {
	Days              int                  `json:"days"`
	TotalCalls        int64                `json:"total_calls"`
	ErrorCalls        int64                `json:"error_calls"`
	TotalTokens       int64                `json:"total_tokens"`
	PromptTokens      int64                `json:"prompt_tokens"`
	CompletionTokens  int64                `json:"completion_tokens"`
	GlobalDailyUsed   int64                `json:"global_daily_used"`
	GlobalDailyBudget int64                `json:"global_daily_budget"`
	ByScene           []AIUsageSummaryItem `json:"by_scene"`
	ByModel           []AIUsageSummaryItem `json:"by_model"`
	Daily             []AIUsageDailyItem   `json:"daily"`
	Projects          []AIUsageProjectItem `json:"projects"`
}

type AIQuotaInput struct {
	ScopeType         string     `json:"scope_type" binding:"required"`
	ScopeID           *uuid.UUID `json:"scope_id"`
	DailyTokenLimit   int64      `json:"daily_token_limit"`
	MonthlyTokenLimit int64      `json:"monthly_token_limit"`
	Enabled           *bool      `json:"enabled"`
}

type AINL2SQLRequest struct {
	ProjectID   uuid.UUID `json:"project_id" binding:"required"`
	Environment string    `json:"environment"`
	Question    string    `json:"question" binding:"required"`
}

type AINL2SQLProposal struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Environment string    `json:"environment"`
	Question    string    `json:"question"`
	SQL         string    `json:"sql"`
	Explanation string    `json:"explanation"`
	Clarify     string    `json:"clarify,omitempty"`
	Blocked     bool      `json:"blocked"`
	BlockReason string    `json:"block_reason,omitempty"`
	EstTokens   int64     `json:"estimated_tokens"`
}

type AINL2SQLExecuteRequest struct {
	ProjectID   uuid.UUID `json:"project_id" binding:"required"`
	Environment string    `json:"environment"`
	Question    string    `json:"question"`
	SQL         string    `json:"sql" binding:"required"`
	Explanation string    `json:"explanation"`
}

type AINL2SQLExecuteResult struct {
	SQL         string          `json:"sql"`
	Explanation string          `json:"explanation"`
	Result      *SQLQueryResult `json:"result"`
	Blocked     bool            `json:"blocked"`
	BlockReason string          `json:"block_reason,omitempty"`
}

type AIInsightResult struct {
	Markdown     string `json:"markdown"`
	Model        string `json:"model"`
	TotalTokens  int64  `json:"total_tokens"`
	PromptTokens int64  `json:"prompt_tokens"`
	OutputTokens int64  `json:"output_tokens"`
	Fallback     bool   `json:"fallback"`
}

type AIConfigProposalRequest struct {
	ProjectID   uuid.UUID `json:"project_id" binding:"required"`
	GroupID     uuid.UUID `json:"group_id" binding:"required"`
	Environment string    `json:"environment"`
	Instruction string    `json:"instruction" binding:"required"`
}

type AIConfigProposal struct {
	Action       string                 `json:"action"`
	Key          string                 `json:"key"`
	ValueType    string                 `json:"value_type"`
	DefaultValue string                 `json:"default_value"`
	Description  string                 `json:"description"`
	Strategy     map[string]interface{} `json:"strategy,omitempty"`
	Rationale    string                 `json:"rationale"`
	Raw          string                 `json:"raw"`
}

type AIGoldenCaseResult struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Passed   bool   `json:"passed"`
	Reason   string `json:"reason,omitempty"`
	SQL      string `json:"sql,omitempty"`
}

type AIGoldenResult struct {
	Total  int                  `json:"total"`
	Passed int                  `json:"passed"`
	Rate   float64              `json:"rate"`
	Cases  []AIGoldenCaseResult `json:"cases"`
	Model  string               `json:"model"`
}

type AIInspectionRunResult struct {
	Checked  int       `json:"checked"`
	Alerts   int       `json:"alerts"`
	Sent     int       `json:"sent"`
	Silenced int       `json:"silenced"`
	At       time.Time `json:"at"`
}

type AIAgentMessage struct {
	Role    string `json:"role" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type AIAgentRequest struct {
	ProjectID *uuid.UUID       `json:"project_id"`
	Messages  []AIAgentMessage `json:"messages" binding:"required"`
}

type AIAgentResponse struct {
	Reply        string   `json:"reply"`
	Model        string   `json:"model"`
	TotalTokens  int64    `json:"total_tokens"`
	PromptTokens int64    `json:"prompt_tokens"`
	OutputTokens int64    `json:"output_tokens"`
	Tools        []string `json:"tools"`
	Fallback     bool     `json:"fallback"`
}
