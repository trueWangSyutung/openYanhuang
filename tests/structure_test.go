package tests

import (
	"os"
	"testing"
)

func TestProjectStructure(t *testing.T) {
	requiredPaths := []string{
		"../go.mod",
		"../cmd/server/main.go",
		"../internal/handler/handler.go",
		"../internal/service/config_service.go",
		"../internal/realtime/hub.go",
		"../frontend/package.json",
		"../frontend/src/App.js",
		"../docs/API.md",
		"../docs/DEPLOYMENT.md",
		"../deploy/baota/DEPLOY.md",
		"../deploy/baota/deploy.sh",
		"../deploy/baota/init.sql",
		"../deploy/baota/nginx.conf",
		"../deploy/kubernetes/README.md",
		"../deploy/kubernetes/api-deployment.yaml",
		"../deploy/kubernetes/database-deployment.yaml",
		"../sdk/ios/Package.swift",
		"../sdk/ios/README.md",
		"../sdk/android/build.gradle",
		"../sdk/android/README.md",
		"../sdk/android/gradlew",
		"../Dockerfile",
		"../Dockerfile.frontend",
		"../docker-compose.yml",
		"../nginx/nginx.conf",
		"../nginx/nginx.ssl.conf.example",
		"../.github/workflows/ci.yml",
	}
	for _, path := range requiredPaths {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("required project path %s missing: %v", path, err)
		}
	}
}
