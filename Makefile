.PHONY: build run test test-backend test-frontend clean docker-build docker-up docker-down docker-logs fmt fmt-check vet check lint

# 构建应用
build:
	go build -o bin/server ./cmd/server

# 运行应用（启动时自动执行数据库迁移与 RBAC/默认管理员初始化）
run:
	go run ./cmd/server

# 运行后端测试
test: test-backend

test-backend:
	go test ./...

test-frontend:
	cd frontend && CI=true npm test -- --watchAll=false

# 清理构建文件
clean:
	rm -rf bin/ frontend/build/

# 构建Docker镜像
docker-build:
	docker compose build

# 启动Docker服务
docker-up:
	docker compose up -d --build

# 停止Docker服务
docker-down:
	docker compose down

# 查看日志
docker-logs:
	docker compose logs -f

# 代码检查
lint:
	golangci-lint run

# 格式化代码
fmt:
	gofmt -w cmd internal tests

fmt-check:
	@test -z "$$(gofmt -l cmd internal tests)" || (echo "gofmt required:" && gofmt -l cmd internal tests && exit 1)

# 检查代码
vet:
	go vet ./...

check: fmt-check vet test
