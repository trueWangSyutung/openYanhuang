package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yanhuang/yanhuang/internal/model"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	m.Run()
}

func TestHasPermission(t *testing.T) {
	user := &model.User{
		Roles: []model.Role{
			{
				Code: "developer",
				Permissions: []model.Permission{
					{Resource: "config_item", Action: "read"},
					{Resource: "project", Action: "read"},
				},
			},
		},
	}
	if !HasPermission(user, "config_item", "read") {
		t.Fatal("expected exact permission to match")
	}
	if HasPermission(user, "config_item", "delete") {
		t.Fatal("expected missing action to be denied")
	}
	if HasPermission(nil, "config_item", "read") {
		t.Fatal("nil user must be denied")
	}

	wildcard := &model.User{Roles: []model.Role{{Code: "admin", Permissions: []model.Permission{{Resource: "*", Action: "*"}}}}}
	if !HasPermission(wildcard, "anything", "update") {
		t.Fatal("wildcard permission should match")
	}

	superAdmin := &model.User{Roles: []model.Role{{Code: "super_admin"}}}
	if !HasPermission(superAdmin, "user", "manage") {
		t.Fatal("super_admin should bypass permission lists")
	}
}

func TestRequirePermission(t *testing.T) {
	newRouter := func(user *model.User) *gin.Engine {
		r := gin.New()
		r.GET("/test", func(c *gin.Context) {
			if user != nil {
				c.Set("user", user)
			}
			c.Next()
		}, RequirePermission("project", "read"), func(c *gin.Context) {
			c.Status(http.StatusOK)
		})
		return r
	}

	allowed := newRouter(&model.User{Roles: []model.Role{{Code: "developer", Permissions: []model.Permission{{Resource: "project", Action: "read"}}}}})
	rec := httptest.NewRecorder()
	allowed.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	denied := newRouter(&model.User{Roles: []model.Role{{Code: "viewer", Permissions: []model.Permission{{Resource: "config_item", Action: "read"}}}}})
	rec = httptest.NewRecorder()
	denied.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}

	unauthenticated := newRouter(nil)
	rec = httptest.NewRecorder()
	unauthenticated.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	r := gin.New()
	r.POST("/login", LoginRateLimit(2, time.Minute), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after limit, got %d", rec.Code)
	}

	otherIP := httptest.NewRequest(http.MethodPost, "/login", nil)
	otherIP.RemoteAddr = "203.0.113.11:1234"
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, otherIP)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected different IP to be allowed, got %d", rec.Code)
	}
}

func TestRequestIDAndMaxBodySize(t *testing.T) {
	r := gin.New()
	r.Use(RequestID(), MaxBodySize(5))
	r.POST("/body", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/body", strings.NewReader("ok"))
	req.Header.Set("X-Request-ID", "custom-request-id")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-Request-ID") != "custom-request-id" {
		t.Fatalf("expected echoed request id, got %q", rec.Header().Get("X-Request-ID"))
	}

	large := httptest.NewRequest(http.MethodPost, "/body", strings.NewReader("too-large-body"))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, large)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rec.Code)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("expected generated request id")
	}
}

func TestAuditAction(t *testing.T) {
	tests := []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodPost, "/api/v1/approvals/1/approve", "approve"},
		{http.MethodPost, "/api/v1/approvals/1/reject", "reject"},
		{http.MethodPost, "/api/v1/config-items/1/rollback", "rollback"},
		{http.MethodPost, "/api/v1/experiments/1/start", "start"},
		{http.MethodPost, "/api/v1/users/1/reset-password", "reset_password"},
		{http.MethodPost, "/api/v1/apps/1/regenerate-key", "regenerate_key"},
		{http.MethodPost, "/api/v1/apps/1/status", "update_status"},
		{http.MethodPost, "/api/v1/users/1/roles", "add_role"},
		{http.MethodDelete, "/api/v1/users/1/roles/2", "remove_role"},
		{http.MethodPost, "/api/v1/projects", "create"},
		{http.MethodPut, "/api/v1/projects/1", "update"},
		{http.MethodDelete, "/api/v1/projects/1", "delete"},
		{http.MethodGet, "/api/v1/projects/1", "get"},
	}
	for _, tt := range tests {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(tt.method, tt.path, nil)
		if got := auditAction(c, tt.method); got != tt.want {
			t.Errorf("auditAction(%s %s) = %q, want %q", tt.method, tt.path, got, tt.want)
		}
	}
}
