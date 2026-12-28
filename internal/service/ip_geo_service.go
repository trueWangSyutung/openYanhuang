package service

import (
	"net"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang"
	"github.com/yanhuang/yanhuang/internal/config"
)

// IPProfile 客户端 IP 解析后的地理与地址组信息
type IPProfile struct {
	IP       string   `json:"ip"`
	Country  string   `json:"country,omitempty"`
	Province string   `json:"province,omitempty"`
	City     string   `json:"city,omitempty"`
	Groups   []string `json:"groups,omitempty"`
	Resolved bool     `json:"resolved"`
}

type ipGeoService struct {
	mu      sync.RWMutex
	reader  *maxminddb.Reader
	enabled bool
	cache   map[string]cachedIPProfile
	ttl     time.Duration
}

type cachedIPProfile struct {
	profile   IPProfile
	expiresAt time.Time
}

func newIPGeoService(cfg *config.Config) *ipGeoService {
	service := &ipGeoService{
		cache: make(map[string]cachedIPProfile),
		ttl:   time.Duration(cfg.GeoIP.CacheTTL) * time.Second,
	}
	reader, err := maxminddb.Open(cfg.GeoIP.DatabasePath)
	if err == nil {
		service.reader = reader
		service.enabled = true
	}
	return service
}

func (s *ipGeoService) Resolve(rawIP string, groups []ipGroupRanges) IPProfile {
	profile := IPProfile{IP: rawIP}
	if rawIP == "" {
		return profile
	}
	if cached, ok := s.fromCache(rawIP); ok {
		return applyIPGroups(cached, groups)
	}
	if s.enabled {
		var result struct {
			Country struct {
				ISOCode string            `maxminddb:"iso_code"`
				Names   map[string]string `maxminddb:"names"`
			} `maxminddb:"country"`
			Subdivisions []struct {
				Names map[string]string `maxminddb:"names"`
			} `maxminddb:"subdivisions"`
			City struct {
				Names map[string]string `maxminddb:"names"`
			} `maxminddb:"city"`
		}
		ip := net.ParseIP(rawIP)
		if ip != nil && s.reader.Lookup(ip, &result) == nil {
			profile.Country = result.Country.ISOCode
			if profile.Country == "" {
				profile.Country = firstMapValue(result.Country.Names)
			}
			if len(result.Subdivisions) > 0 {
				profile.Province = firstMapValue(result.Subdivisions[0].Names)
			}
			profile.City = firstMapValue(result.City.Names)
			profile.Resolved = true
		}
		s.putCache(rawIP, profile)
	}
	return applyIPGroups(profile, groups)
}

func (s *ipGeoService) fromCache(rawIP string) (IPProfile, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.cache[rawIP]
	if !ok || time.Now().After(entry.expiresAt) {
		return IPProfile{}, false
	}
	return entry.profile, true
}

func (s *ipGeoService) putCache(rawIP string, profile IPProfile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[rawIP] = cachedIPProfile{profile: profile, expiresAt: time.Now().Add(s.ttl)}
	if len(s.cache) > 10000 {
		for key, entry := range s.cache {
			if time.Now().After(entry.expiresAt) {
				delete(s.cache, key)
			}
		}
		if len(s.cache) > 20000 {
			s.cache = make(map[string]cachedIPProfile)
		}
	}
}

type ipGroupRanges struct {
	Code  string
	CIDRs []*net.IPNet
}

func applyIPGroups(profile IPProfile, groups []ipGroupRanges) IPProfile {
	if profile.IP == "" {
		return profile
	}
	ip := net.ParseIP(profile.IP)
	if ip == nil {
		return profile
	}
	var matched []string
	for _, group := range groups {
		for _, cidr := range group.CIDRs {
			if cidr.Contains(ip) {
				matched = append(matched, group.Code)
				break
			}
		}
	}
	profile.Groups = matched
	return profile
}

func firstMapValue(values map[string]string) string {
	if value, ok := values["zh-CN"]; ok {
		return value
	}
	if value, ok := values["en"]; ok {
		return value
	}
	for _, value := range values {
		return value
	}
	return ""
}
