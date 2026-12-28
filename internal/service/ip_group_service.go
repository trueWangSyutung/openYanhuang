package service

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
	"github.com/yanhuang/yanhuang/internal/repository"
	"gorm.io/gorm"
)

// IPGroupService IP 地址组服务接口
type IPGroupService interface {
	Create(group *model.IPGroup) (*model.IPGroup, error)
	GetByID(id uuid.UUID) (*model.IPGroup, error)
	Update(group *model.IPGroup) (*model.IPGroup, error)
	Delete(id uuid.UUID) error
	List(projectID uuid.UUID, page, pageSize int) ([]model.IPGroup, int64, error)
	GroupRanges(projectID uuid.UUID) []ipGroupRanges
}

type ipGroupService struct {
	repo   *repository.Repository
	mu     sync.RWMutex
	ranges map[uuid.UUID]cachedIPGroupRanges
}

type cachedIPGroupRanges struct {
	value     []ipGroupRanges
	expiresAt time.Time
}

func NewIPGroupService(repo *repository.Repository) IPGroupService {
	return &ipGroupService{repo: repo, ranges: make(map[uuid.UUID]cachedIPGroupRanges)}
}

func (s *ipGroupService) Create(group *model.IPGroup) (*model.IPGroup, error) {
	if _, err := s.repo.Project.GetByID(group.ProjectID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := s.repo.IPGroup.GetByCode(group.ProjectID, group.Code); err == nil {
		return nil, ErrCodeAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if group.Status == "" {
		group.Status = "active"
	}
	if err := validateIPAddresses(group.Addresses); err != nil {
		return nil, err
	}
	if err := s.repo.IPGroup.Create(group); err != nil {
		return nil, err
	}
	s.invalidate(group.ProjectID)
	return s.repo.IPGroup.GetByID(group.ID)
}

func (s *ipGroupService) GetByID(id uuid.UUID) (*model.IPGroup, error) {
	return s.repo.IPGroup.GetByID(id)
}

func (s *ipGroupService) Update(group *model.IPGroup) (*model.IPGroup, error) {
	existing, err := s.repo.IPGroup.GetByID(group.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if existing.ProjectID != group.ProjectID {
		return nil, fmt.Errorf("%w: project_id cannot be changed", ErrInvalidParam)
	}
	other, err := s.repo.IPGroup.GetByCode(group.ProjectID, group.Code)
	if err == nil && other.ID != group.ID {
		return nil, ErrCodeAlreadyExists
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := validateIPAddresses(group.Addresses); err != nil {
		return nil, err
	}
	if group.Status == "" {
		group.Status = existing.Status
	}
	if err := s.repo.IPGroup.Update(group); err != nil {
		return nil, err
	}
	s.invalidate(group.ProjectID)
	return s.repo.IPGroup.GetByID(group.ID)
}

func (s *ipGroupService) Delete(id uuid.UUID) error {
	group, err := s.repo.IPGroup.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if err := s.repo.IPGroup.Delete(id); err != nil {
		return err
	}
	s.invalidate(group.ProjectID)
	return nil
}

func (s *ipGroupService) List(projectID uuid.UUID, page, pageSize int) ([]model.IPGroup, int64, error) {
	return s.repo.IPGroup.ListByProject(projectID, page, pageSize)
}

func (s *ipGroupService) GroupRanges(projectID uuid.UUID) []ipGroupRanges {
	s.mu.RLock()
	entry, ok := s.ranges[projectID]
	s.mu.RUnlock()
	if ok && time.Now().Before(entry.expiresAt) {
		return entry.value
	}
	groups, _, err := s.repo.IPGroup.ListByProject(projectID, 1, 100)
	if err != nil {
		return nil
	}
	ranges := make([]ipGroupRanges, 0, len(groups))
	for _, group := range groups {
		if group.Status != "active" {
			continue
		}
		parsed := make([]*net.IPNet, 0, len(group.Addresses))
		for _, address := range group.Addresses {
			_, network, err := net.ParseCIDR(normalizeCIDR(address.CIDR))
			if err == nil {
				parsed = append(parsed, network)
			}
		}
		if len(parsed) > 0 {
			ranges = append(ranges, ipGroupRanges{Code: group.Code, CIDRs: parsed})
		}
	}
	s.mu.Lock()
	s.ranges[projectID] = cachedIPGroupRanges{value: ranges, expiresAt: time.Now().Add(5 * time.Minute)}
	s.mu.Unlock()
	return ranges
}

func (s *ipGroupService) invalidate(projectID uuid.UUID) {
	s.mu.Lock()
	delete(s.ranges, projectID)
	s.mu.Unlock()
}

func validateIPAddresses(addresses []model.IPAddress) error {
	for _, address := range addresses {
		normalized := normalizeCIDR(address.CIDR)
		_, _, err := net.ParseCIDR(normalized)
		if err != nil {
			return fmt.Errorf("%w: invalid CIDR %q", ErrInvalidParam, address.CIDR)
		}
	}
	return nil
}

func normalizeCIDR(value string) string {
	if ip := net.ParseIP(value); ip != nil {
		if ip.To4() != nil {
			return value + "/32"
		}
		return value + "/128"
	}
	return value
}
