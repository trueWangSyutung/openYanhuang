package service

import (
	"net"
	"testing"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

func TestNormalizeCIDRIpv4(t *testing.T) {
	if got := normalizeCIDR("203.0.113.5"); got != "203.0.113.5/32" {
		t.Fatalf("unexpected normalized IPv4: %s", got)
	}
}

func TestNormalizeCIDRIpv6(t *testing.T) {
	if got := normalizeCIDR("2001:db8::1"); got != "2001:db8::1/128" {
		t.Fatalf("unexpected normalized IPv6: %s", got)
	}
}

func TestWhitelistMatchesCIDR(t *testing.T) {
	s := &configService{}
	matched := s.isInWhitelist([]model.Whitelist{{
		Type:   "ip_cidr",
		Values: []string{"10.0.0.0/8"},
	}}, &DeviceInfo{IP: "10.1.2.3"})
	if !matched {
		t.Fatal("expected CIDR whitelist match")
	}
}

func TestConditionMatchesIPGroup(t *testing.T) {
	s := &configService{}
	matched := s.matchCondition(model.StrategyCondition{
		Dimension: "ip_group",
		Operator:  "in",
		Values:    []string{"office"},
	}, &DeviceInfo{IPProfile: IPProfile{Groups: []string{"office"}}})
	if !matched {
		t.Fatal("expected IP group condition match")
	}
}

func TestApplyIPGroupsUsesCIDR(t *testing.T) {
	_, network, err := net.ParseCIDR("192.0.2.0/24")
	if err != nil {
		t.Fatal(err)
	}
	profile := applyIPGroups(IPProfile{IP: "192.0.2.10"}, []ipGroupRanges{{Code: "branch", CIDRs: []*net.IPNet{network}}})
	if len(profile.Groups) != 1 || profile.Groups[0] != "branch" {
		t.Fatalf("unexpected groups: %v", profile.Groups)
	}
}

func TestEnvironmentSyncValidation(t *testing.T) {
	svc := &environmentService{}
	_, err := svc.Sync(uuid.New(), "dev", "", nil, uuid.Nil)
	if err == nil {
		t.Fatal("expected invalid parameter error")
	}
}
