package service

import (
	"errors"
	"fmt"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthService 认证服务接口
type AuthService interface {
	Login(username, password string) (*LoginResponse, error)
	Register(username, email, password, fullName string) (*model.User, error)
	ValidateToken(tokenString string) (*jwt.Token, error)
	GetUserFromToken(tokenString string) (*model.User, error)
	InitDefaultAdmin() error
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token               string `json:"token"`
	UserID              string `json:"user_id"`
	ForceChangePassword bool   `json:"force_change_password"`
}

type authService struct {
	repo *repository.Repository
	cfg  *config.Config
}

// 默认管理员信息（首次登录必须修改密码）
const (
	DefaultAdminUsername = "admin"
	DefaultAdminPassword = "admin"
	DefaultAdminEmail    = "admin@yanhuang.local"
)

func NewAuthService(repo *repository.Repository, cfg *config.Config) AuthService {
	return &authService{
		repo: repo,
		cfg:  cfg,
	}
}

func validatePasswordStrength(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidParam)
	}
	hasLetter, hasDigit := false, false
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
		if hasLetter && hasDigit {
			return nil
		}
	}
	return fmt.Errorf("%w: password must contain letters and digits", ErrInvalidParam)
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// InitDefaultAdmin 初始化默认管理员用户与RBAC数据
func (s *authService) InitDefaultAdmin() error {
	if err := seedRBAC(s.repo); err != nil {
		return err
	}

	superAdminRole, err := s.repo.Role.GetByCode("super_admin")
	if err != nil {
		return err
	}

	admin, err := s.repo.User.GetByUsername(DefaultAdminUsername)
	if err == nil {
		return s.repo.User.AddRole(admin.ID, superAdminRole.ID, nil)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	bcryptHash, err := hashPassword(DefaultAdminPassword)
	if err != nil {
		return err
	}

	admin = &model.User{
		Username:           DefaultAdminUsername,
		Email:              DefaultAdminEmail,
		PasswordHash:       bcryptHash,
		FullName:           "系统管理员",
		Status:             "active",
		NeedChangePassword: true,
	}

	if err := s.repo.User.Create(admin); err != nil {
		return err
	}

	return s.repo.User.AddRole(admin.ID, superAdminRole.ID, nil)
}

func (s *authService) Login(username, password string) (*LoginResponse, error) {
	user, err := s.repo.User.GetByUsername(username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if user.Status != "active" {
		return nil, errors.New("user account is disabled")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	expiration := s.cfg.JWT.Expiration
	if expiration <= 0 {
		expiration = 24
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID.String(),
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * time.Duration(expiration)).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.cfg.JWT.Secret))
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:               tokenString,
		UserID:              user.ID.String(),
		ForceChangePassword: user.NeedChangePassword,
	}, nil
}

func (s *authService) Register(username, email, password, fullName string) (*model.User, error) {
	if !s.cfg.Auth.AllowRegister {
		return nil, ErrForbidden
	}

	if _, err := s.repo.User.GetByUsername(username); err == nil {
		return nil, errors.New("username already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if _, err := s.repo.User.GetByEmail(email); err == nil {
		return nil, errors.New("email already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if err := validatePasswordStrength(password); err != nil {
		return nil, err
	}

	bcryptHash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: bcryptHash,
		FullName:     fullName,
		Status:       "active",
	}

	if err := s.repo.User.Create(user); err != nil {
		return nil, err
	}

	if role, err := s.repo.Role.GetByCode("viewer"); err == nil {
		_ = s.repo.User.AddRole(user.ID, role.ID, nil)
	}

	return user, nil
}

func (s *authService) ValidateToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token signing method")
		}
		return []byte(s.cfg.JWT.Secret), nil
	})
}

func (s *authService) GetUserFromToken(tokenString string) (*model.User, error) {
	token, err := s.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return nil, errors.New("invalid token claims")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.User.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user.Status != "active" {
		return nil, errors.New("user account is disabled")
	}
	return user, nil
}
