package service

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

func TestSplitPermission(t *testing.T) {
	resource, action, ok := splitPermission("project:read")
	if !ok || resource != "project" || action != "read" {
		t.Fatalf("unexpected split result: %s/%s/%v", resource, action, ok)
	}
	if _, _, ok := splitPermission("invalid"); ok {
		t.Fatal("expected invalid permission format")
	}
}

func TestRoleServiceCannotGrantUnknownPermission(t *testing.T) {
	s := &roleService{}
	actor := &model.User{Roles: []model.Role{{
		Permissions: []model.Permission{{Resource: "project", Action: "read"}},
	}}}
	err := s.ensureCanGrant(actor, []string{"project:update"})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden error, got %v", err)
	}
}

func TestRoleServiceSystemRolesAreProtected(t *testing.T) {
	if !isSystemRole("super_admin") || isSystemRole("custom_editor") {
		t.Fatal("unexpected system role classification")
	}
}

func TestContainsSuperAdminRequiresGlobalAssignment(t *testing.T) {
	roleID := uuid.New()
	roles := map[uuid.UUID]model.Role{roleID: {Code: "super_admin"}}
	projectID := uuid.New()
	if containsSuperAdmin([]UserRoleAssignment{{RoleID: roleID, ProjectID: &projectID}}, roles) {
		t.Fatal("project-scoped super_admin assignment should not count as global")
	}
	if !containsSuperAdmin([]UserRoleAssignment{{RoleID: roleID}}, roles) {
		t.Fatal("global super_admin assignment not detected")
	}
}
