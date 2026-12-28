package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/crypto"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// NotificationService 审批通知服务接口
type NotificationService interface {
	Create(channel *model.NotificationChannel, secret map[string]interface{}) (*model.NotificationChannel, error)
	GetByID(id uuid.UUID) (*model.NotificationChannel, error)
	Update(channel *model.NotificationChannel, secret map[string]interface{}) (*model.NotificationChannel, error)
	Delete(id uuid.UUID) error
	List(projectID uuid.UUID, page, pageSize int) ([]model.NotificationChannel, int64, error)
	Send(projectID uuid.UUID, channelIDs []uuid.UUID, event string, subject string, body string) []NotificationSendResult
	Test(channelID uuid.UUID) error
}

type NotificationSendResult struct {
	ChannelID uuid.UUID `json:"channel_id"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	Error     string    `json:"error,omitempty"`
}

type notificationService struct {
	repo *repository.Repository
	cfg  *config.Config
	http *http.Client
}

func NewNotificationService(repo *repository.Repository, cfg *config.Config) NotificationService {
	return &notificationService{
		repo: repo,
		cfg:  cfg,
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *notificationService) Create(channel *model.NotificationChannel, secret map[string]interface{}) (*model.NotificationChannel, error) {
	if _, err := s.repo.Project.GetByID(channel.ProjectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !isSupportedNotificationType(channel.Type) {
		return nil, fmt.Errorf("%w: unsupported notification channel type", ErrInvalidParam)
	}
	encoded, err := crypto.Seal(toJSON(secret), s.cfg.Security.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidParam, err.Error())
	}
	channel.ConfigEncrypted = encoded
	if err := s.repo.Notification.Create(channel); err != nil {
		return nil, err
	}
	return channel, nil
}

func (s *notificationService) GetByID(id uuid.UUID) (*model.NotificationChannel, error) {
	return s.repo.Notification.GetByID(id)
}

func (s *notificationService) Update(channel *model.NotificationChannel, secret map[string]interface{}) (*model.NotificationChannel, error) {
	existing, err := s.repo.Notification.GetByID(channel.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if existing.ProjectID != channel.ProjectID {
		return nil, fmt.Errorf("%w: project_id cannot be changed", ErrInvalidParam)
	}
	if !isSupportedNotificationType(channel.Type) {
		return nil, fmt.Errorf("%w: unsupported notification channel type", ErrInvalidParam)
	}
	encoded, err := crypto.Seal(toJSON(secret), s.cfg.Security.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidParam, err.Error())
	}
	channel.ConfigEncrypted = encoded
	if err := s.repo.Notification.Update(channel); err != nil {
		return nil, err
	}
	return channel, nil
}

func (s *notificationService) Delete(id uuid.UUID) error {
	if err := s.repo.Notification.Delete(id); err != nil {
		return err
	}
	return nil
}

func (s *notificationService) List(projectID uuid.UUID, page, pageSize int) ([]model.NotificationChannel, int64, error) {
	return s.repo.Notification.ListByProject(projectID, page, pageSize)
}

func (s *notificationService) Send(projectID uuid.UUID, channelIDs []uuid.UUID, event string, subject string, body string) []NotificationSendResult {
	results := make([]NotificationSendResult, 0, len(channelIDs))
	for _, channelID := range channelIDs {
		channel, err := s.repo.Notification.GetByID(channelID)
		result := NotificationSendResult{ChannelID: channelID, Status: "failed"}
		if err != nil {
			result.Error = err.Error()
			results = append(results, result)
			continue
		}
		result.Type = channel.Type
		if channel.ProjectID != projectID || !channel.Enabled {
			result.Status = "skipped"
			results = append(results, result)
			continue
		}
		if err := s.sendChannel(channel, event, subject, body); err != nil {
			result.Error = err.Error()
			s.logFailure(channel, event, subject, err)
		} else {
			result.Status = "sent"
		}
		results = append(results, result)
	}
	return results
}

func (s *notificationService) Test(channelID uuid.UUID) error {
	channel, err := s.repo.Notification.GetByID(channelID)
	if err != nil {
		return ErrNotFound
	}
	return s.sendChannel(channel, "notification.test", "YanHuang 通知测试", "这是一条来自炎黄云配置平台的测试通知。")
}

func (s *notificationService) sendChannel(channel *model.NotificationChannel, event string, subject string, body string) error {
	secret := map[string]interface{}{}
	decoded, err := crypto.Open(channel.ConfigEncrypted, s.cfg.Security.EncryptionKey)
	if err != nil {
		return err
	}
	if decoded != "" {
		if err := json.Unmarshal([]byte(decoded), &secret); err != nil {
			return err
		}
	}
	switch channel.Type {
	case "webhook":
		return s.sendWebhook(secret, event, subject, body)
	case "email":
		return s.sendEmail(secret, subject, body)
	case "dingtalk":
		return s.sendDingTalk(secret, subject, body)
	case "feishu":
		return s.sendFeishu(secret, subject, body)
	case "wecom":
		return s.sendWeCom(secret, subject, body)
	default:
		return fmt.Errorf("%w: unsupported notification channel type", ErrInvalidParam)
	}
}

func (s *notificationService) sendWebhook(secret map[string]interface{}, event string, subject string, body string) error {
	target, _ := secret["url"].(string)
	if target == "" {
		return fmt.Errorf("%w: webhook url is required", ErrInvalidParam)
	}
	payload, err := json.Marshal(map[string]interface{}{"event": event, "subject": subject, "body": body})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token, _ := secret["token"].(string); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if signingSecret, _ := secret["signing_secret"].(string); signingSecret != "" {
		mac := hmac.New(sha256.New, []byte(signingSecret))
		mac.Write(payload)
		req.Header.Set("X-YanHuang-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	return s.do(req)
}

func (s *notificationService) sendEmail(secret map[string]interface{}, subject string, body string) error {
	host, _ := secret["host"].(string)
	to, _ := secret["to"].(string)
	if host == "" || to == "" {
		return fmt.Errorf("%w: email host and recipients are required", ErrInvalidParam)
	}
	portFloat, ok := toFloat(secret["port"])
	port := int(portFloat)
	if !ok || port == 0 {
		port = 587
	}
	username, _ := secret["username"].(string)
	password, _ := secret["password"].(string)
	from := username
	if from == "" {
		return fmt.Errorf("%w: email username is required", ErrInvalidParam)
	}
	message := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		body,
	}, "\r\n")
	auth := smtp.PlainAuth("", username, password, host)
	return smtp.SendMail(fmt.Sprintf("%s:%d", host, port), auth, from, strings.Split(to, ","), []byte(message))
}

func (s *notificationService) sendDingTalk(secret map[string]interface{}, subject string, body string) error {
	target, _ := secret["webhook"].(string)
	if target == "" {
		return fmt.Errorf("%w: dingtalk webhook is required", ErrInvalidParam)
	}
	if signingSecret, _ := secret["secret"].(string); signingSecret != "" {
		timestamp := fmt.Sprint(time.Now().UnixMilli())
		mac := hmac.New(sha256.New, []byte(signingSecret))
		_, _ = mac.Write([]byte(timestamp + "\n" + signingSecret))
		signature := hex.EncodeToString(mac.Sum(nil))
		parsed, err := url.Parse(target)
		if err != nil {
			return err
		}
		query := parsed.Query()
		query.Set("timestamp", timestamp)
		query.Set("sign", signature)
		parsed.RawQuery = query.Encode()
		target = parsed.String()
	}
	payload, err := json.Marshal(map[string]interface{}{
		"msgtype": "text",
		"text":    map[string]string{"content": subject + "\n" + body},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return s.do(req)
}

func (s *notificationService) sendFeishu(secret map[string]interface{}, subject string, body string) error {
	target, _ := secret["webhook"].(string)
	if target == "" {
		return fmt.Errorf("%w: feishu webhook is required", ErrInvalidParam)
	}
	payload, err := json.Marshal(map[string]interface{}{
		"msg_type": "text",
		"content":  map[string]string{"text": subject + "\n" + body},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return s.do(req)
}

func (s *notificationService) sendWeCom(secret map[string]interface{}, subject string, body string) error {
	target, _ := secret["webhook"].(string)
	if target == "" {
		return fmt.Errorf("%w: wecom webhook is required", ErrInvalidParam)
	}
	payload, err := json.Marshal(map[string]interface{}{
		"msgtype": "text",
		"text":    map[string]string{"content": subject + "\n" + body},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return s.do(req)
}

func (s *notificationService) do(req *http.Request) error {
	resp, err := s.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("notification endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
	}
	return nil
}

func (s *notificationService) logFailure(channel *model.NotificationChannel, event string, subject string, err error) {
	slog.Warn("approval_notification_failed", "channel_id", channel.ID, "type", channel.Type, "event", event, "subject", subject, "error", err)
}

func isSupportedNotificationType(value string) bool {
	switch value {
	case "webhook", "email", "dingtalk", "feishu", "wecom":
		return true
	default:
		return false
	}
}

func toJSON(value map[string]interface{}) string {
	if len(value) == 0 {
		return "{}"
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(raw)
}
