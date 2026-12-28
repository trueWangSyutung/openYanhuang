package service

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用户服务接口
type UserService interface {
	Create(username, email, password, fullName string) (*model.User, error)
	GetByID(id uuid.UUID) (*model.User, error)
	Update(id uuid.UUID, fullName, email string) (*model.User, error)
	Delete(id uuid.UUID, actorID uuid.UUID) error
	List(page, pageSize int) ([]model.User, int64, error)
	ChangePassword(id uuid.UUID, oldPassword, newPassword string) error
	ResetPassword(id uuid.UUID, newPassword string) error
	AddRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error
	RemoveRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error
	GetUserRoles(userID uuid.UUID) ([]model.Role, error)
}

type userService struct {
	repo *repository.Repository
}

func NewUserService(repo *repository.Repository) UserService {
	return &userService{repo: repo}
}

func (s *userService) Create(username, email, password, fullName string) (*model.User, error) {
	if _, err := s.repo.User.GetByUsername(username); err == nil {
		return nil, ErrCodeAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if _, err := s.repo.User.GetByEmail(email); err == nil {
		return nil, ErrCodeAlreadyExists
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

func (s *userService) GetByID(id uuid.UUID) (*model.User, error) {
	return s.repo.User.GetByID(id)
}

func (s *userService) Update(id uuid.UUID, fullName, email string) (*model.User, error) {
	user, err := s.repo.User.GetByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	user.FullName = fullName
	user.Email = email

	if err := s.repo.User.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) Delete(id uuid.UUID, actorID uuid.UUID) error {
	if id == actorID {
		return fmt.Errorf("%w: cannot delete yourself", ErrForbidden)
	}
	user, err := s.repo.User.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	for _, role := range user.Roles {
		if role.Code != "super_admin" {
			continue
		}
		count, err := s.repo.User.CountByRole("super_admin")
		if err != nil {
			return err
		}
		if count <= 1 {
			return fmt.Errorf("%w: cannot delete the last super_admin", ErrForbidden)
		}
		break
	}
	return s.repo.User.Delete(id)
}

func (s *userService) List(page, pageSize int) ([]model.User, int64, error) {
	return s.repo.User.List(page, pageSize)
}

func (s *userService) ChangePassword(id uuid.UUID, oldPassword, newPassword string) error {
	user, err := s.repo.User.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return ErrUnauthorized
	}

	if err := validatePasswordStrength(newPassword); err != nil {
		return err
	}

	bcryptHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = bcryptHash
	user.NeedChangePassword = false
	return s.repo.User.Update(user)
}

// ResetPassword 管理员重置指定用户密码（无需旧密码）
func (s *userService) ResetPassword(id uuid.UUID, newPassword string) error {
	user, err := s.repo.User.GetByID(id)
	if err != nil {
		return ErrNotFound
	}

	if err := validatePasswordStrength(newPassword); err != nil {
		return err
	}

	bcryptHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = bcryptHash
	user.NeedChangePassword = true
	return s.repo.User.Update(user)
}

func (s *userService) AddRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error {
	return s.repo.User.AddRole(userID, roleID, projectID)
}

func (s *userService) RemoveRole(userID, roleID uuid.UUID, projectID *uuid.UUID) error {
	return s.repo.User.RemoveRole(userID, roleID, projectID)
}

func (s *userService) GetUserRoles(userID uuid.UUID) ([]model.Role, error) {
	return s.repo.User.GetUserRoles(userID)
}
