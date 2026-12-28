package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/crypto"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
)

// AppService 应用服务接口
type AppService interface {
	Create(projectID uuid.UUID, name, packageName, description string) (*model.App, error)
	GetByID(id uuid.UUID) (*model.App, error)
	GetByAppKey(appKey string) (*model.App, error)
	Update(id uuid.UUID, name, description string) (*model.App, error)
	UpdateStatus(id uuid.UUID, status string) (*model.App, error)
	Delete(id uuid.UUID) error
	ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.App, int64, error)
	RegenerateAppKey(id uuid.UUID) (*model.App, error)
	ValidateApp(appKey, packageName string) (*model.App, error)
}

type appService struct {
	repo *repository.Repository
	cfg  *config.Config
}

func NewAppService(repo *repository.Repository, cfg *config.Config) AppService {
	return &appService{repo: repo, cfg: cfg}
}

func (s *appService) encryptSecret(value string) string {
	if s.cfg == nil || s.cfg.Security.EncryptionKey == "" {
		return value
	}
	encrypted, err := crypto.Seal(value, s.cfg.Security.EncryptionKey)
	if err != nil {
		return value
	}
	return encrypted
}

func (s *appService) Create(projectID uuid.UUID, name, packageName, description string) (*model.App, error) {
	// 检查项目是否存在
	_, err := s.repo.Project.GetByID(projectID)
	if err != nil {
		return nil, ErrNotFound
	}

	// 检查包名是否已存在
	_, err = s.repo.App.GetByPackageName(packageName)
	if err == nil {
		return nil, errors.New("package_name already exists")
	}

	// 生成App Key和App Secret
	appKey := generateRandomKey(32)
	appSecret := s.encryptSecret(generateRandomKey(64))

	app := &model.App{
		ProjectID:   projectID,
		Name:        name,
		PackageName: packageName,
		AppKey:      appKey,
		AppSecret:   appSecret,
		Description: description,
		Status:      "active",
	}

	if err := s.repo.App.Create(app); err != nil {
		return nil, err
	}

	return app, nil
}

func (s *appService) GetByID(id uuid.UUID) (*model.App, error) {
	return s.repo.App.GetByID(id)
}

func (s *appService) GetByAppKey(appKey string) (*model.App, error) {
	return s.repo.App.GetByAppKey(appKey)
}

func (s *appService) Update(id uuid.UUID, name, description string) (*model.App, error) {
	app, err := s.repo.App.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	app.Name = name
	app.Description = description

	if err := s.repo.App.Update(app); err != nil {
		return nil, err
	}

	return app, nil
}

func (s *appService) UpdateStatus(id uuid.UUID, status string) (*model.App, error) {
	if status != "active" && status != "disabled" {
		return nil, fmt.Errorf("%w: status must be active or disabled", ErrInvalidParam)
	}
	app, err := s.repo.App.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	app.Status = status
	if err := s.repo.App.Update(app); err != nil {
		return nil, err
	}
	return app, nil
}

func (s *appService) Delete(id uuid.UUID) error {
	return s.repo.App.Delete(id)
}

func (s *appService) ListByProject(projectID uuid.UUID, page, pageSize int) ([]model.App, int64, error) {
	return s.repo.App.ListByProject(projectID, page, pageSize)
}

func (s *appService) RegenerateAppKey(id uuid.UUID) (*model.App, error) {
	app, err := s.repo.App.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	// 重新生成App Key和App Secret
	app.AppKey = generateRandomKey(32)
	app.AppSecret = s.encryptSecret(generateRandomKey(64))

	if err := s.repo.App.Update(app); err != nil {
		return nil, err
	}

	return app, nil
}

func (s *appService) ValidateApp(appKey, packageName string) (*model.App, error) {
	return s.repo.App.ValidateApp(appKey, packageName)
}

// generateRandomKey 生成随机密钥
func generateRandomKey(length int) string {
	bytes := make([]byte, (length+1)/2)
	if _, err := rand.Read(bytes); err != nil {
		panic(fmt.Sprintf("failed to generate random key: %v", err))
	}
	return hex.EncodeToString(bytes)[:length]
}
