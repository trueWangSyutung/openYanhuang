package service

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/yanhuang/yanhuang/internal/cache"
	"github.com/yanhuang/yanhuang/internal/config"
	"github.com/yanhuang/yanhuang/internal/crypto"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Login(username, password string) (*LoginResponse, error)
	VerifyTOTP(challengeID, code string) (*LoginResponse, error)
	SetupTOTP(userID uuid.UUID) (*TOTPSetup, error)
	EnableTOTP(userID uuid.UUID, code string) (*model.User, error)
	DisableTOTP(userID uuid.UUID, password string) (*model.User, error)
	Register(username, email, password, fullName string) (*model.User, error)
	ValidateToken(tokenString string) (*jwt.Token, error)
	GetUserFromToken(tokenString string) (*model.User, error)
	InitDefaultAdmin() error
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token               string `json:"token,omitempty"`
	UserID              string `json:"user_id"`
	ForceChangePassword bool   `json:"force_change_password"`
	RequiresTwoFactor   bool   `json:"requires_two_factor"`
	ChallengeID         string `json:"challenge_id,omitempty"`
}

// TOTPSetup 2FA 设置结果
type TOTPSetup struct {
	Secret string `json:"secret"`
	URL    string `json:"url"`
}

type authService struct {
	repo  *repository.Repository
	cfg   *config.Config
	cache *cache.Cache
}

// 默认管理员信息（首次登录必须修改密码）
const (
	DefaultAdminUsername = "admin"
	DefaultAdminPassword = "admin"
	DefaultAdminEmail    = "admin@yanhuang.local"
)

func NewAuthService(repo *repository.Repository, cfg *config.Config, c *cache.Cache) AuthService {
	return &authService{
		repo:  repo,
		cfg:   cfg,
		cache: c,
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
	if err := seedApprovalTemplates(s.repo); err != nil {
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
	if user.TotpEnabled {
		challengeID := uuid.NewString()
		s.cache.SetJSON(context.Background(), "yanhuang:2fa:"+challengeID, user.ID.String(), 5*time.Minute)
		return &LoginResponse{UserID: user.ID.String(), RequiresTwoFactor: true, ChallengeID: challengeID}, nil
	}
	return s.issueToken(user)
}

func (s *authService) issueToken(user *model.User) (*LoginResponse, error) {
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
	return &LoginResponse{Token: tokenString, UserID: user.ID.String(), ForceChangePassword: user.NeedChangePassword}, nil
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

func (s *authService) VerifyTOTP(challengeID, code string) (*LoginResponse, error) {
	if challengeID == "" || code == "" {
		return nil, errors.New("challenge_id and code are required")
	}
	var userID string
	if !s.cache.GetJSON(context.Background(), "yanhuang:2fa:"+challengeID, &userID) {
		return nil, errors.New("two-factor challenge expired")
	}
	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return nil, errors.New("invalid two-factor challenge")
	}
	user, err := s.repo.User.GetByID(parsedID)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	secret, err := crypto.Open(user.TotpSecret, s.cfg.Security.EncryptionKey)
	if err != nil {
		return nil, errors.New("two-factor configuration is invalid")
	}
	if !totp.Validate(code, secret) {
		return nil, errors.New("invalid two-factor code")
	}
	s.cache.Delete(context.Background(), "yanhuang:2fa:"+challengeID)
	return s.issueToken(user)
}

func (s *authService) SetupTOTP(userID uuid.UUID) (*TOTPSetup, error) {
	user, err := s.repo.User.GetByID(userID)
	if err != nil {
		return nil, err
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "YanHuang",
		AccountName: user.Username,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, err
	}
	encrypted, err := crypto.Seal(key.Secret(), s.cfg.Security.EncryptionKey)
	if err != nil {
		return nil, err
	}
	s.cache.SetJSON(context.Background(), "yanhuang:2fa:pending:"+user.ID.String(), encrypted, 10*time.Minute)
	return &TOTPSetup{Secret: key.Secret(), URL: key.URL()}, nil
}

func (s *authService) EnableTOTP(userID uuid.UUID, code string) (*model.User, error) {
	user, err := s.repo.User.GetByID(userID)
	if err != nil {
		return nil, err
	}
	var encrypted string
	if !s.cache.GetJSON(context.Background(), "yanhuang:2fa:pending:"+user.ID.String(), &encrypted) {
		return nil, errors.New("two-factor setup expired")
	}
	secret, err := crypto.Open(encrypted, s.cfg.Security.EncryptionKey)
	if err != nil {
		return nil, err
	}
	if !totp.Validate(code, secret) {
		return nil, errors.New("invalid two-factor code")
	}
	user.TotpSecret = encrypted
	user.TotpEnabled = true
	if err := s.repo.User.Update(user); err != nil {
		return nil, err
	}
	s.cache.Delete(context.Background(), "yanhuang:2fa:pending:"+user.ID.String())
	return user, nil
}

func (s *authService) DisableTOTP(userID uuid.UUID, password string) (*model.User, error) {
	user, err := s.repo.User.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}
	user.TotpEnabled = false
	user.TotpSecret = ""
	if err := s.repo.User.Update(user); err != nil {
		return nil, err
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
