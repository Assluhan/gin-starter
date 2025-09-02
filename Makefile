.PHONY: help build run test clean deps lint format docker-build docker-run

# 默认目标
help:
	@echo "可用的命令:"
	@echo "  build        - 构建项目"
	@echo "  run          - 运行项目"
	@echo "  test         - 运行测试"
	@echo "  clean        - 清理构建文件"
	@echo "  deps         - 下载依赖"
	@echo "  lint         - 代码检查"
	@echo "  format       - 代码格式化"
	@echo "  docker-build - 构建Docker镜像"
	@echo "  docker-run   - 运行Docker容器"
	@echo ""
	@echo "数据库管理命令:"
	@echo "  db-start     - 启动所有数据库服务"
	@echo "  db-stop      - 停止所有数据库服务"
	@echo "  db-restart   - 重启所有数据库服务"
	@echo "  db-status    - 查看数据库服务状态"
	@echo "  db-logs      - 查看数据库服务日志"
	@echo "  db-clean     - 清理所有数据库容器和数据"

# 构建项目
build:
	@echo "构建项目..."
	@mkdir -p bin
	@go build -o bin/server ./cmd/server
	@echo "构建完成: bin/server"

# 运行项目
run:
	@echo "运行项目..."
	@go run ./cmd/server

# 运行测试
test:
	@echo "运行测试..."
	@go test -v ./...

# 清理构建文件
clean:
	@echo "清理构建文件..."
	@rm -rf bin/
	@go clean
	@echo "清理完成"

# 下载依赖
deps:
	@echo "下载依赖..."
	@go mod download
	@go mod tidy
	@echo "依赖下载完成"

# 代码检查
lint:
	@echo "代码检查..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint 未安装，跳过代码检查"; \
	fi

# 代码格式化
format:
	@echo "代码格式化..."
	@go fmt ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "goimports 未安装，跳过导入格式化"; \
	fi

# 构建Docker镜像
docker-build:
	@echo "构建Docker镜像..."
	@docker build -t gin-starter:latest .
	@echo "Docker镜像构建完成"

# 运行Docker容器
docker-run:
	@echo "运行Docker容器..."
	@docker run -d \
		--name gin-starter \
		-p 8080:8080 \
		-v $(PWD)/config:/root/config \
		gin-starter:latest
	@echo "Docker容器启动完成，访问 http://localhost:8080"

# 停止Docker容器
docker-stop:
	@echo "停止Docker容器..."
	@docker stop gin-starter || true
	@docker rm gin-starter || true
	@echo "Docker容器已停止并删除"

# 交叉编译
build-all: clean
	@echo "交叉编译..."
	@mkdir -p bin
	@GOOS=linux GOARCH=amd64 go build -o bin/server-linux-amd64 ./cmd/server
	@GOOS=windows GOARCH=amd64 go build -o bin/server-windows-amd64.exe ./cmd/server
	@GOOS=darwin GOARCH=amd64 go build -o bin/server-darwin-amd64 ./cmd/server
	@GOOS=linux GOARCH=arm64 go build -o bin/server-linux-arm64 ./cmd/server
	@echo "交叉编译完成"

# 安装依赖工具
install-tools:
	@echo "安装开发工具..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/swaggo/swag/cmd/swag@latest
	@echo "开发工具安装完成"

# 生成Swagger文档
swagger:
	@echo "生成Swagger文档..."
	@if command -v swag >/dev/null 2>&1; then \
		swag init -g cmd/server/main.go -o docs; \
		echo "Swagger文档生成完成"; \
	else \
		echo "swag 未安装，请先运行: make install-tools"; \
	fi

# 开发模式（自动重载）
dev:
	@echo "开发模式启动..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "air 未安装，使用普通模式运行..."; \
		go run ./cmd/server; \
	fi

# 安装air（热重载工具）
install-air:
	@echo "安装air..."
	@go install github.com/cosmtrek/air@latest
	@echo "air安装完成"

# 创建配置文件模板
config-template:
	@echo "创建配置文件模板..."
	@if [ ! -f config/config.yaml ]; then \
		cp config/config.yaml.example config/config.yaml; \
		echo "配置文件模板已创建: config/config.yaml.example"; \
	else \
		echo "配置文件已存在"; \
	fi

# 创建必要的目录
create-dirs:
	@echo "创建必要的目录..."
	@mkdir -p logs uploads exports static templates/report
	@echo "目录创建完成"

# 完整初始化
init: create-dirs config-template deps
	@echo "项目初始化完成"
	@echo "请编辑 config/config.yaml 配置文件"
	@echo "然后运行: make run"

# 显示项目信息
info:
	@echo "项目信息:"
	@echo "  名称: Gin Starter"
	@echo "  版本: 1.0.0"
	@echo "  Go版本: $(shell go version)"
	@echo "  模块: $(shell go list -m)"
	@echo "  工作目录: $(PWD)"

# 数据库管理命令
db-start:
	@echo "启动数据库服务..."
	@if [ -f "scripts/db.sh" ]; then \
		./scripts/db.sh start all; \
	else \
		echo "数据库管理脚本不存在"; \
	fi

db-stop:
	@echo "停止数据库服务..."
	@if [ -f "scripts/db.sh" ]; then \
		./scripts/db.sh stop all; \
	else \
		echo "数据库管理脚本不存在"; \
	fi

db-restart:
	@echo "重启数据库服务..."
	@if [ -f "scripts/db.sh" ]; then \
		./scripts/db.sh restart all; \
	else \
		echo "数据库管理脚本不存在"; \
	fi

db-status:
	@echo "查看数据库服务状态..."
	@if [ -f "scripts/db.sh" ]; then \
		./scripts/db.sh status; \
	else \
		echo "数据库管理脚本不存在"; \
	fi

db-logs:
	@echo "查看数据库服务日志..."
	@if [ -f "scripts/db.sh" ]; then \
		./scripts/db.sh logs; \
	else \
		echo "数据库管理脚本不存在"; \
	fi

db-clean:
	@echo "清理数据库服务..."
	@if [ -f "scripts/db.sh" ]; then \
		./scripts/db.sh clean; \
	else \
		echo "数据库管理脚本不存在"; \
	fi

# 使用Docker Compose管理服务
compose-up:
	@echo "使用Docker Compose启动所有服务..."
	@docker-compose up -d
	@echo "所有服务启动完成"

compose-down:
	@echo "使用Docker Compose停止所有服务..."
	@docker-compose down
	@echo "所有服务已停止"

compose-restart:
	@echo "使用Docker Compose重启所有服务..."
	@docker-compose restart
	@echo "所有服务已重启"

compose-logs:
	@echo "查看Docker Compose服务日志..."
	@docker-compose logs -f

compose-status:
	@echo "查看Docker Compose服务状态..."
	@docker-compose ps
