package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/ai"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/crypto"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

type AIService interface {
	Status() AIStatus
	ListModels() ([]model.AIModel, error)
	CreateModel(input AIModelInput) (*model.AIModel, error)
	UpdateModel(id uuid.UUID, input AIModelInput) (*model.AIModel, error)
	DeleteModel(id uuid.UUID) error
	TestModel(ctx context.Context, id uuid.UUID) (*AITestResult, error)
	UsageStats(days int, projectID *uuid.UUID) (*AIUsageStats, error)
	ListQuotas() ([]model.AIQuota, error)
	SetQuota(input AIQuotaInput) (*model.AIQuota, error)
	GenerateNL2SQL(ctx context.Context, req AINL2SQLRequest, userID uuid.UUID) (*AINL2SQLProposal, error)
	ExecuteNL2SQL(ctx context.Context, req AINL2SQLExecuteRequest, userID uuid.UUID) (*AINL2SQLExecuteResult, error)
	ExperimentInsight(ctx context.Context, experimentID, userID uuid.UUID) (*AIInsightResult, error)
	ApprovalSummary(ctx context.Context, ticketID, userID uuid.UUID) (*AIInsightResult, error)
	ConfigProposal(ctx context.Context, req AIConfigProposalRequest, userID uuid.UUID) (*AIConfigProposal, error)
	EvaluateGolden(ctx context.Context, userID uuid.UUID) (*AIGoldenResult, error)
	ListInspectionAlerts(projectID *uuid.UUID, page, pageSize int) ([]model.AIInspectionAlert, int64, error)
	RunInspection(ctx context.Context) (*AIInspectionRunResult, error)
	AgentChatStream(ctx context.Context, req AIAgentRequest, userID uuid.UUID, emit func(delta string) error) (*AIAgentResponse, error)
	StartMaintenance(ctx context.Context) error
}

type aiService struct {
	repo      *repository.Repository
	cfg       *config.Config
	cache     *cache.Cache
	provider  ai.Provider
	analytics AnalyticsService
	metrics   ExperimentMetricService
	approval  ApprovalService
	notify    NotificationService
	sem       chan struct{}

	schemaMu       sync.RWMutex
	schemaCache    string
	schemaCachedAt time.Time
}

func NewAIService(repo *repository.Repository, cfg *config.Config, c *cache.Cache, analytics AnalyticsService, metrics ExperimentMetricService, approval ApprovalService, notify NotificationService) AIService {
	concurrency := cfg.AI.GlobalConcurrency
	if concurrency <= 0 {
		concurrency = 4
	}
	return &aiService{
		repo:      repo,
		cfg:       cfg,
		cache:     c,
		provider:  ai.NewHTTPProvider(),
		analytics: analytics,
		metrics:   metrics,
		approval:  approval,
		notify:    notify,
		sem:       make(chan struct{}, concurrency),
	}
}

func (s *aiService) Status() AIStatus {
	scenes := make([]string, 0, 4)
	if s.cfg.AI.NL2SQLEnabled {
		scenes = append(scenes, "nl2sql")
	}
	if s.cfg.AI.InsightEnabled {
		scenes = append(scenes, "insight")
	}
	if s.cfg.AI.ProposalEnabled {
		scenes = append(scenes, "proposal")
	}
	if s.cfg.AI.InspectionEnabled {
		scenes = append(scenes, "inspection")
	}
	return AIStatus{
		Enabled: s.cfg.AI.Enabled, Provider: s.cfg.AI.Provider, Model: s.cfg.AI.Model,
		Scenes: scenes, DailyBudget: s.cfg.AI.GlobalDailyTokenBudget,
		ProjectDaily:   s.cfg.AI.ProjectDailyTokenBudget,
		ProjectMonthly: s.cfg.AI.ProjectMonthlyTokenBudget,
		RatePerHour:    s.cfg.AI.RateLimitPerHour,
	}
}

func (s *aiService) ListModels() ([]model.AIModel, error) {
	var models []model.AIModel
	err := s.repo.DB().Order("is_default DESC, created_at ASC").Find(&models).Error
	return models, err
}

func (s *aiService) CreateModel(input AIModelInput) (*model.AIModel, error) {
	record, err := s.buildModel(input, nil)
	if err != nil {
		return nil, err
	}
	if record.IsDefault {
		_ = s.repo.DB().Model(&model.AIModel{}).Where("is_default = ?", true).Update("is_default", false).Error
	}
	if err := s.repo.DB().Create(record).Error; err != nil {
		return nil, err
	}
	return record, nil
}

func (s *aiService) UpdateModel(id uuid.UUID, input AIModelInput) (*model.AIModel, error) {
	var existing model.AIModel
	if err := s.repo.DB().First(&existing, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	updated, err := s.buildModel(input, &existing)
	if err != nil {
		return nil, err
	}
	updated.ID = existing.ID
	updated.CreatedAt = existing.CreatedAt
	if updated.IsDefault {
		_ = s.repo.DB().Model(&model.AIModel{}).Where("id <> ? AND is_default = ?", id, true).Update("is_default", false).Error
	}
	if err := s.repo.DB().Save(updated).Error; err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *aiService) DeleteModel(id uuid.UUID) error {
	result := s.repo.DB().Delete(&model.AIModel{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *aiService) buildModel(input AIModelInput, existing *model.AIModel) (*model.AIModel, error) {
	provider := strings.ToLower(strings.TrimSpace(input.Provider))
	if provider == "" {
		provider = "openai"
	}
	temperature := 0.1
	if input.Temperature != nil {
		temperature = *input.Temperature
	}
	maxTokens := 2048
	if input.MaxTokens != nil && *input.MaxTokens > 0 {
		maxTokens = *input.MaxTokens
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	record := &model.AIModel{
		Name: strings.TrimSpace(input.Name), Provider: provider,
		BaseURL: strings.TrimRight(strings.TrimSpace(input.BaseURL), "/"),
		Model:   strings.TrimSpace(input.Model), Temperature: temperature, MaxTokens: maxTokens,
		Enabled: enabled, IsDefault: input.IsDefault,
	}
	if existing != nil {
		record.APIKeyEncrypted = existing.APIKeyEncrypted
	}
	if input.APIKey != nil && strings.TrimSpace(*input.APIKey) != "" {
		sealed, err := crypto.Seal(strings.TrimSpace(*input.APIKey), s.cfg.Security.EncryptionKey)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to encrypt api key", ErrInvalidParam)
		}
		record.APIKeyEncrypted = sealed
	}
	return record, nil
}

func (s *aiService) TestModel(ctx context.Context, id uuid.UUID) (*AITestResult, error) {
	cfg, modelName, err := s.resolveModel(id)
	if err != nil {
		return nil, err
	}
	started := time.Now()
	_, err = s.provider.Chat(ctx, cfg, []ai.ChatMessage{
		{Role: "system", Content: "You are a connectivity probe. Reply with OK."},
		{Role: "user", Content: "ping"},
	}, false)
	latency := time.Since(started).Milliseconds()
	if err != nil {
		return &AITestResult{OK: false, Model: modelName, LatencyMs: latency, Message: err.Error()}, nil
	}
	return &AITestResult{OK: true, Model: modelName, LatencyMs: latency, Message: "连接成功"}, nil
}

func (s *aiService) resolveModel(id uuid.UUID) (ai.ModelConfig, string, error) {
	var record model.AIModel
	query := s.repo.DB()
	if id != uuid.Nil {
		if err := query.First(&record, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ai.ModelConfig{}, "", ErrNotFound
			}
			return ai.ModelConfig{}, "", err
		}
	} else {
		err := query.Where("enabled = ?", true).Order("is_default DESC, created_at ASC").First(&record).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return ai.ModelConfig{}, "", err
		}
	}
	if record.ID == uuid.Nil {
		return ai.ModelConfig{
			Provider: s.cfg.AI.Provider, BaseURL: s.cfg.AI.BaseURL, APIKey: s.cfg.AI.APIKey,
			Model: s.cfg.AI.Model, Temperature: s.cfg.AI.Temperature, MaxTokens: s.cfg.AI.MaxTokens,
			Timeout: time.Duration(s.cfg.AI.TimeoutSeconds) * time.Second,
		}, s.cfg.AI.Model, nil
	}
	if !record.Enabled && id != uuid.Nil {
		return ai.ModelConfig{}, "", fmt.Errorf("%w: model is disabled", ErrInvalidStatus)
	}
	key := ""
	if record.APIKeyEncrypted != "" {
		opened, err := crypto.Open(record.APIKeyEncrypted, s.cfg.Security.EncryptionKey)
		if err != nil {
			return ai.ModelConfig{}, "", fmt.Errorf("%w: failed to decrypt api key", ErrInvalidParam)
		}
		key = opened
	}
	return ai.ModelConfig{
		Provider: record.Provider, BaseURL: record.BaseURL, APIKey: key, Model: record.Model,
		Temperature: record.Temperature, MaxTokens: record.MaxTokens,
		Timeout: time.Duration(s.cfg.AI.TimeoutSeconds) * time.Second,
	}, record.Model, nil
}

func (s *aiService) ensureEnabled() error {
	if !s.cfg.AI.Enabled {
		return fmt.Errorf("%w: AI features are disabled", ErrForbidden)
	}
	return nil
}

func (s *aiService) callChat(ctx context.Context, scene string, userID uuid.UUID, projectID *uuid.UUID, modelID uuid.UUID, messages []ai.ChatMessage, jsonMode bool) (*ai.ChatResult, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if err := s.checkQuota(ctx, userID, projectID); err != nil {
		return nil, err
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: request cancelled", ErrInvalidParam)
	}
	modelCfg, modelName, err := s.resolveModel(modelID)
	if err != nil {
		return nil, err
	}
	if modelCfg.MaxTokens <= 0 {
		modelCfg.MaxTokens = s.cfg.AI.MaxTokens
	}
	started := time.Now()
	result, err := s.provider.Chat(ctx, modelCfg, messages, jsonMode)
	latency := time.Since(started).Milliseconds()
	status := "ok"
	errText := ""
	var promptTokens, completionTokens int64
	if err != nil {
		status = "error"
		errText = err.Error()
	} else {
		promptTokens, completionTokens = result.PromptTokens, result.OutputTokens
	}
	s.recordUsage(userID, projectID, scene, modelName, promptTokens, completionTokens, latency, status, errText)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *aiService) recordUsage(userID uuid.UUID, projectID *uuid.UUID, scene, modelName string, prompt, completion, latencyMs int64, status, errText string) {
	entry := model.AIUsageLog{
		UserID: userID, ProjectID: projectID, Scene: scene, Model: modelName,
		PromptTokens: prompt, CompletionTokens: completion, TotalTokens: prompt + completion,
		LatencyMs: latencyMs, Status: status, Error: truncateString(errText, 500),
	}
	if err := s.repo.DB().Create(&entry).Error; err != nil {
		slog.Warn("ai_usage_log_write_failed", "error", err)
	}
}

func (s *aiService) checkQuota(ctx context.Context, userID uuid.UUID, projectID *uuid.UUID) error {
	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	// Per-user hourly rate limit (Redis INCR, DB fallback).
	if s.cache != nil && s.cache.Enabled() {
		key := fmt.Sprintf("yanhuang:ai:rate:%s:%s", userID.String(), now.Format("2006010215"))
		if client := s.cache.Client(); client != nil {
			if count, err := client.Incr(ctx, key).Result(); err == nil {
				if count == 1 {
					_ = client.Expire(ctx, key, time.Hour).Err()
				}
				if int(count) > s.cfg.AI.RateLimitPerHour {
					return fmt.Errorf("%w: hourly AI request limit exceeded", ErrForbidden)
				}
			}
		}
	} else {
		var hourly int64
		s.repo.DB().Model(&model.AIUsageLog{}).Where("user_id = ? AND created_at >= ?", userID, now.Add(-time.Hour)).Count(&hourly)
		if int(hourly) >= s.cfg.AI.RateLimitPerHour {
			return fmt.Errorf("%w: hourly AI request limit exceeded", ErrForbidden)
		}
	}

	globalLimit := s.quotaLimit("global", nil, s.cfg.AI.GlobalDailyTokenBudget, 0)
	if globalLimit > 0 {
		var used int64
		s.repo.DB().Model(&model.AIUsageLog{}).Where("status = ? AND created_at >= ?", "ok", dayStart).Select("COALESCE(SUM(total_tokens),0)").Scan(&used)
		if used >= globalLimit {
			return fmt.Errorf("%w: global daily AI token budget exceeded", ErrForbidden)
		}
	}
	if projectID != nil {
		dailyLimit := s.quotaLimit("project", projectID, s.cfg.AI.ProjectDailyTokenBudget, 0)
		if dailyLimit > 0 {
			var used int64
			s.repo.DB().Model(&model.AIUsageLog{}).Where("project_id = ? AND status = ? AND created_at >= ?", *projectID, "ok", dayStart).Select("COALESCE(SUM(total_tokens),0)").Scan(&used)
			if used >= dailyLimit {
				return fmt.Errorf("%w: project daily AI token budget exceeded", ErrForbidden)
			}
		}
		monthlyLimit := s.quotaLimit("project", projectID, 0, s.cfg.AI.ProjectMonthlyTokenBudget)
		if monthlyLimit > 0 {
			var used int64
			s.repo.DB().Model(&model.AIUsageLog{}).Where("project_id = ? AND status = ? AND created_at >= ?", *projectID, "ok", monthStart).Select("COALESCE(SUM(total_tokens),0)").Scan(&used)
			if used >= monthlyLimit {
				return fmt.Errorf("%w: project monthly AI token budget exceeded", ErrForbidden)
			}
		}
	}
	return nil
}

func (s *aiService) quotaLimit(scope string, scopeID *uuid.UUID, fallbackDaily, fallbackMonthly int64) int64 {
	var quota model.AIQuota
	query := s.repo.DB().Where("scope_type = ? AND enabled = ?", scope, true)
	if scopeID != nil {
		query = query.Where("scope_id = ?", *scopeID)
	} else {
		query = query.Where("scope_id IS NULL")
	}
	if err := query.First(&quota).Error; err == nil {
		if fallbackDaily > 0 || fallbackMonthly == 0 {
			if quota.DailyTokenLimit > 0 {
				return quota.DailyTokenLimit
			}
		}
		if quota.MonthlyTokenLimit > 0 {
			return quota.MonthlyTokenLimit
		}
	}
	if fallbackDaily > 0 {
		return fallbackDaily
	}
	return fallbackMonthly
}

func (s *aiService) ListQuotas() ([]model.AIQuota, error) {
	var quotas []model.AIQuota
	err := s.repo.DB().Order("scope_type ASC, created_at ASC").Find(&quotas).Error
	return quotas, err
}

func (s *aiService) SetQuota(input AIQuotaInput) (*model.AIQuota, error) {
	scope := strings.ToLower(strings.TrimSpace(input.ScopeType))
	if scope != "global" && scope != "project" {
		return nil, fmt.Errorf("%w: scope_type must be global or project", ErrInvalidParam)
	}
	if scope == "project" && (input.ScopeID == nil || *input.ScopeID == uuid.Nil) {
		return nil, fmt.Errorf("%w: project quota requires scope_id", ErrInvalidParam)
	}
	if scope == "global" {
		input.ScopeID = nil
	}
	if input.DailyTokenLimit < 0 || input.MonthlyTokenLimit < 0 {
		return nil, fmt.Errorf("%w: token limits cannot be negative", ErrInvalidParam)
	}
	var existing model.AIQuota
	query := s.repo.DB().Where("scope_type = ?", scope)
	if input.ScopeID == nil {
		query = query.Where("scope_id IS NULL")
	} else {
		query = query.Where("scope_id = ?", *input.ScopeID)
	}
	err := query.First(&existing).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	if existing.ID == uuid.Nil {
		existing = model.AIQuota{
			ScopeType: scope, ScopeID: input.ScopeID,
			DailyTokenLimit: input.DailyTokenLimit, MonthlyTokenLimit: input.MonthlyTokenLimit, Enabled: enabled,
		}
		if err := s.repo.DB().Create(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	existing.DailyTokenLimit = input.DailyTokenLimit
	existing.MonthlyTokenLimit = input.MonthlyTokenLimit
	existing.Enabled = enabled
	if err := s.repo.DB().Save(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

func (s *aiService) UsageStats(days int, projectID *uuid.UUID) (*AIUsageStats, error) {
	if days < 1 || days > 90 {
		days = 30
	}
	since := time.Now().UTC().AddDate(0, 0, -days)
	dayStart := time.Date(time.Now().UTC().Year(), time.Now().UTC().Month(), time.Now().UTC().Day(), 0, 0, 0, 0, time.UTC)
	base := s.repo.DB().Model(&model.AIUsageLog{}).Where("created_at >= ?", since)
	if projectID != nil {
		base = base.Where("project_id = ?", *projectID)
	}
	var totals struct {
		Calls      int64
		Errors     int64
		Prompt     int64
		Completion int64
		Total      int64
	}
	base.Select("COUNT(*) AS calls, SUM(CASE WHEN status <> 'ok' THEN 1 ELSE 0 END) AS errors, COALESCE(SUM(prompt_tokens),0) AS prompt, COALESCE(SUM(completion_tokens),0) AS completion, COALESCE(SUM(total_tokens),0) AS total").Scan(&totals)
	stats := &AIUsageStats{
		Days: days, TotalCalls: totals.Calls, ErrorCalls: totals.Errors,
		TotalTokens: totals.Total, PromptTokens: totals.Prompt, CompletionTokens: totals.Completion,
		GlobalDailyBudget: s.cfg.AI.GlobalDailyTokenBudget,
	}
	s.repo.DB().Model(&model.AIUsageLog{}).Where("status = ? AND created_at >= ?", "ok", dayStart).Select("COALESCE(SUM(total_tokens),0)").Scan(&stats.GlobalDailyUsed)

	byScene := []AIUsageSummaryItem{}
	s.repo.DB().Model(&model.AIUsageLog{}).Where("created_at >= ?", since).Select("scene, COALESCE(SUM(total_tokens),0) AS total_tokens, COUNT(*) AS calls, SUM(CASE WHEN status <> 'ok' THEN 1 ELSE 0 END) AS errors, COALESCE(SUM(prompt_tokens),0) AS prompt_tokens, COALESCE(SUM(completion_tokens),0) AS completion_tokens, COALESCE(AVG(latency_ms),0) AS avg_latency_ms").Group("scene").Order("total_tokens DESC").Scan(&byScene)
	stats.ByScene = byScene
	byModel := []AIUsageSummaryItem{}
	s.repo.DB().Model(&model.AIUsageLog{}).Where("created_at >= ?", since).Select("model, COALESCE(SUM(total_tokens),0) AS total_tokens, COUNT(*) AS calls, SUM(CASE WHEN status <> 'ok' THEN 1 ELSE 0 END) AS errors, COALESCE(SUM(prompt_tokens),0) AS prompt_tokens, COALESCE(SUM(completion_tokens),0) AS completion_tokens, COALESCE(AVG(latency_ms),0) AS avg_latency_ms").Group("model").Order("total_tokens DESC").Scan(&byModel)
	stats.ByModel = byModel
	daily := []AIUsageDailyItem{}
	s.repo.DB().Model(&model.AIUsageLog{}).Where("created_at >= ?", since).Select("TO_CHAR(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS date, COUNT(*) AS calls, COALESCE(SUM(total_tokens),0) AS total_tokens").Group("date").Order("date ASC").Scan(&daily)
	stats.Daily = daily
	projects := []AIUsageProjectItem{}
	s.repo.DB().Model(&model.AIUsageLog{}).Where("created_at >= ? AND project_id IS NOT NULL", since).Select("project_id, COUNT(*) AS calls, COALESCE(SUM(total_tokens),0) AS total_tokens").Group("project_id").Order("total_tokens DESC").Limit(20).Scan(&projects)
	stats.Projects = projects
	return stats, nil
}

func truncateString(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}

func toJSONMap(value string) map[string]interface{} {
	decoded := map[string]interface{}{}
	_ = json.Unmarshal([]byte(value), &decoded)
	return decoded
}
