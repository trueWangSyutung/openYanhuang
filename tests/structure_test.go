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
		"../internal/service/access_service.go",
		"../internal/service/ip_group_service.go",
		"../internal/service/notification_service.go",
		"../internal/service/experiment_metric_service.go",
		"../internal/service/ai_service.go",
		"../internal/service/ai_nl2sql_service.go",
		"../internal/handler/ai_handler.go",
		"../internal/ai/provider.go",
		"../internal/ai/golden_cases.json",
		"../frontend/src/pages/AIManagement.js",
		"../frontend/src/pages/AIUsage.js",
		"../frontend/src/components/AIMarkdown.js",
		"../internal/observability/metrics.go",
		"../internal/observability/tracing.go",
		"../internal/crypto/crypto.go",
		"../internal/realtime/hub.go",
		"../frontend/package.json",
		"../frontend/src/App.js",
		"../frontend/src/pages/DeviceList.js",
		"../frontend/src/pages/EnvironmentList.js",
		"../frontend/src/pages/IPGroupList.js",
		"../frontend/src/pages/PlatformSettings.js",
		"../frontend/src/pages/SubUserPermissions.js",
		"../frontend/src/pages/ExperimentMetricsDashboard.js",
		"../docs/API.md",
		"../docs/ARCHITECTURE.md",
		"../docs/DEPLOYMENT.md",
		"../deploy/binary/README.md",
		"../deploy/binary/deploy.sh",
		"../deploy/binary/nginx-api-snippet.conf",
		"../deploy/binary/yanhuang.service",
		"../deploy/baota/DEPLOY.md",
		"../deploy/baota/deploy.sh",
		"../deploy/baota/init.sql",
		"../deploy/baota/nginx.conf",
		"../deploy/kubernetes/README.md",
		"../deploy/kubernetes/api-deployment.yaml",
		"../deploy/kubernetes/database-deployment.yaml",
		"../deploy/kubernetes/frontend-deployment.yaml",
		"../sdk/ios/Package.swift",
		"../sdk/ios/README.md",
		"../sdk/android/build.gradle",
		"../sdk/android/src/main/java/com/yanhuang/sdk/model/DeviceProfile.java",
		"../sdk/android/src/main/java/com/yanhuang/sdk/internal/JsonUtils.java",
		"../sdk/android-demo/README.md",
		"../sdk/android-demo/gradlew",
		"../sdk/android-demo/app/build.gradle",
		"../sdk/android-demo/app/src/main/AndroidManifest.xml",
		"../sdk/android-demo/app/src/main/java/com/yanhuang/sdk/demo/MainActivity.kt",
		"../sdk/android-demo/app/src/main/java/com/yanhuang/sdk/demo/DemoViewModel.kt",
		"../sdk/ios/Sources/YanHuangSDK/Core/YanHuangClient.swift",
		"../sdk/ios/Sources/YanHuangSDK/Telemetry/TelemetryModels.swift",
		"../sdk/android/README.md",
		"../sdk/android/gradlew",
		"../scripts/release.sh",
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
