package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/ai"
	"github.com/yanhuang/yanhuang/internal/model"
	"gorm.io/gorm"
)

func (s *aiService) AgentChatStream(ctx context.Context, req AIAgentRequest, userID uuid.UUID, emit func(delta string) error) (*AIAgentResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if len(req.Messages) == 0 || len(req.Messages) > 20 {
		return nil, fmt.Errorf("%w: conversation must contain 1 to 20 messages", ErrInvalidParam)
	}
	contextText, err := s.agentContext(req.ProjectID)
	if err != nil {
		return nil, err
	}
	messages := []ai.ChatMessage{
		{Role: "system", Content: `你是 YanHuang 云配置平台的 AI Agent，帮助用户接入 SDK、管理项目配置、AB 实验、设备埋点、数据分析和部署运维。
你可以使用提供的项目上下文回答数据问题。不要编造上下文之外的数据；需要写操作时，明确告诉用户在哪个页面完成并经过审批。
回答使用中文 Markdown，简洁、可执行。不要输出任何密钥或密码。
` + contextText},
	}
	for _, msg := range req.Messages {
		role := strings.ToLower(strings.TrimSpace(msg.Role))
		if role != "user" && role != "assistant" {
			continue
		}
		content := strings.TrimSpace(msg.Content)
		if content == "" {
			continue
		}
		if len(content) > 4000 {
			content = content[:4000]
		}
		messages = append(messages, ai.ChatMessage{Role: role, Content: content})
	}
	if len(messages) == 1 {
		return nil, fmt.Errorf("%w: at least one user message is required", ErrInvalidParam)
	}
	result, err := s.streamChat(ctx, "agent", userID, req.ProjectID, messages, emit)
	if err != nil {
		return nil, err
	}
	return &AIAgentResponse{
		Reply: result.Content, Model: result.Model,
		PromptTokens: result.PromptTokens, OutputTokens: result.OutputTokens,
		TotalTokens: result.PromptTokens + result.OutputTokens,
		Tools:       []string{},
	}, nil
}

func (s *aiService) streamChat(ctx context.Context, scene string, userID uuid.UUID, projectID *uuid.UUID, messages []ai.ChatMessage, emit func(string) error) (*ai.ChatResult, error) {
	if err := s.checkQuota(ctx, userID, projectID); err != nil {
		return nil, err
	}
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-ctx.Done():
		return nil, fmt.Errorf("%w: request cancelled", ErrInvalidParam)
	}
	modelCfg, modelName, err := s.resolveModel(uuid.Nil)
	if err != nil {
		return nil, err
	}
	if modelCfg.MaxTokens <= 0 {
		modelCfg.MaxTokens = s.cfg.AI.MaxTokens
	}
	started := time.Now()
	result, err := s.provider.ChatStream(ctx, modelCfg, messages, func(delta string) error {
		if emit == nil {
			return nil
		}
		return emit(delta)
	})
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

func (s *aiService) agentContext(projectID *uuid.UUID) (string, error) {
	var builder strings.Builder
	builder.WriteString("\n平台能力：\n- 配置中心：项目/环境/配置组/配置项/放量策略/发布与回滚/跨环境同步\n- AB 实验：变体流量、指标看板、置信区间、BH 校正、贝叶斯胜出概率\n- 设备与埋点：设备注册、存活率、维度统计、KV 事件、标识重置与匿名化\n- 数据分析：SQL、漏斗、留存、事件属性、CSV 导出\n- 审批：模板市场、字段级差异、超时动作\n")
	if projectID == nil || *projectID == uuid.Nil {
		var projectCount int64
		s.repo.DB().Model(&model.Project{}).Count(&projectCount)
		builder.WriteString(fmt.Sprintf("\n当前范围：全平台，共 %d 个项目。\n", projectCount))
		return builder.String(), nil
	}
	var project model.Project
	if err := s.repo.DB().First(&project, "id = ?", *projectID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", ErrNotFound
		}
		return "", err
	}
	var envCount, appCount, groupCount, experimentCount, approvalCount int64
	s.repo.DB().Model(&model.Environment{}).Where("project_id = ?", project.ID).Count(&envCount)
	s.repo.DB().Model(&model.App{}).Where("project_id = ?", project.ID).Count(&appCount)
	s.repo.DB().Model(&model.ConfigGroup{}).Where("project_id = ?", project.ID).Count(&groupCount)
	s.repo.DB().Model(&model.Experiment{}).Where("project_id = ?", project.ID).Count(&experimentCount)
	s.repo.DB().Model(&model.ApprovalTicket{}).Where("project_id = ? AND status = ?", project.ID, "pending").Count(&approvalCount)
	var deviceTotal, deviceOnline int64
	now := time.Now().UTC()
	s.repo.DB().Model(&model.Device{}).Where("project_id = ?", project.ID).Count(&deviceTotal)
	s.repo.DB().Model(&model.Device{}).Where("project_id = ? AND last_seen_at >= ?", project.ID, now.Add(-5*time.Minute)).Count(&deviceOnline)
	var experiments []model.Experiment
	s.repo.DB().Where("project_id = ?", project.ID).Order("created_at DESC").Limit(10).Find(&experiments)
	builder.WriteString(fmt.Sprintf("\n当前项目：%s（%s），描述：%s\n", project.Name, project.Code, project.Description))
	builder.WriteString(fmt.Sprintf("环境 %d 个，应用 %d 个，配置组 %d 个，实验 %d 个，待审批 %d 个，设备 %d 台（在线约 %d 台）。\n",
		envCount, appCount, groupCount, experimentCount, approvalCount, deviceTotal, deviceOnline))
	if len(experiments) > 0 {
		builder.WriteString("最近实验：")
		for _, exp := range experiments {
			builder.WriteString(fmt.Sprintf("%s(%s) ", exp.Name, exp.Status))
		}
		builder.WriteString("\n")
	}
	return builder.String(), nil
}
