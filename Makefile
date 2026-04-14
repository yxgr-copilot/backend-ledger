# ============================================================
# Makefile - 后端项目常用命令
# 使用方法: make <命令>
# ============================================================

.PHONY: run dev build swagger clean deploy help

# ========== 基本信息 ==========
APP_NAME    := ledger-server
MAIN_ENTRY  := ./cmd/server/
BUILD_DIR   := ./build
CONFIG      := config/config.yaml

# ========== 命令 ==========

## run: 编译并运行服务（端口占用时自动重启）
run: build
	@echo "🔍 检查端口 8080..."
	@if lsof -ti:8080 > /dev/null 2>&1; then \
		echo "⚠️  端口 8080 已被占用，正在停止旧进程..."; \
		lsof -ti:8080 | xargs kill -9 2>/dev/null; \
		sleep 1; \
		echo "✅ 旧进程已停止"; \
	fi
	@echo "🚀 启动服务..."
	./$(BUILD_DIR)/$(APP_NAME) -config $(CONFIG)

## dev: 开发模式运行（热重载需安装air）
dev:
	@echo "🔧 开发模式启动..."
	GOPROXY=https://goproxy.cn,direct go run $(MAIN_ENTRY)

## restart: 仅重启服务（不重新编译）
restart:
	@if lsof -ti:8080 > /dev/null 2>&1; then \
		echo "⚠️  停止旧进程..."; \
		lsof -ti:8080 | xargs kill -9 2>/dev/null; \
		sleep 1; \
	fi
	@echo "🚀 启动服务..."
	./$(BUILD_DIR)/$(APP_NAME) -config $(CONFIG)

## build: 编译二进制文件
build:
	@echo "🔨 编译中..."
	@mkdir -p $(BUILD_DIR)
	GOPROXY=https://goproxy.cn,direct go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_ENTRY)
	@echo "✅ 编译完成: $(BUILD_DIR)/$(APP_NAME)"

## build-linux: 交叉编译Linux版本（用于服务器部署）
build-linux:
	@echo "🔨 交叉编译Linux版本..."
	@mkdir -p $(BUILD_DIR)
	GOPROXY=https://goproxy.cn,direct GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME)-linux $(MAIN_ENTRY)
	@echo "✅ 编译完成: $(BUILD_DIR)/$(APP_NAME)-linux"

## swagger: 重新生成Swagger文档
swagger:
	@echo "📄 生成Swagger文档..."
	$(shell go env GOPATH)/bin/swag init -g cmd/server/main.go -o docs
	@# 修复版本兼容问题
	@sed -i '' '/LeftDelim/d; /RightDelim/d' docs/docs.go
	@echo "✅ 文档已更新: docs/swagger.json"

## tidy: 整理Go模块依赖
tidy:
	@echo "📦 整理依赖..."
	GOPROXY=https://goproxy.cn,direct go mod tidy

## clean: 清理编译产物
clean:
	@echo "🧹 清理中..."
	@rm -rf $(BUILD_DIR)
	@rm -f deploy/deploy-package.tar.gz
	@echo "✅ 清理完成"

## test: 运行测试
test:
	@echo "🧪 运行测试..."
	GOPROXY=https://goproxy.cn,direct go test -v ./...

## fmt: 格式化代码
fmt:
	@echo "✨ 格式化代码..."
	go fmt ./...

## deploy: 编译并打包部署包
deploy: build-linux
	@echo "📦 打包部署文件..."
	@mkdir -p deploy/package
	@cp $(BUILD_DIR)/$(APP_NAME)-linux deploy/package/$(APP_NAME)
	@cp $(CONFIG) deploy/package/config.yaml
	@cp deploy/docker-compose.yml deploy/package/
	@cp deploy/Dockerfile deploy/package/
	@cd deploy/package && tar -czf ../deploy-package.tar.gz *
	@rm -rf deploy/package
	@echo "✅ 部署包: deploy/deploy-package.tar.gz"

## install-air: 安装air热重载工具
install-air:
	@echo "📦 安装air..."
	GOPROXY=https://goproxy.cn,direct go install github.com/air-verse/air@latest
	@echo "✅ 安装完成，使用 make dev-air 启动"

## dev-air: 使用air热重载运行
dev-air:
	@echo "🔧 热重载模式启动..."
	$(shell go env GOPATH)/bin/air

## help: 显示帮助信息
help:
	@echo "📖 可用命令:"
	@echo ""
	@sed -n 's/^## //p' ${MAKEFILE_LIST} | column -t -s ':' | sed 's/^/  /'
	@echo ""
	@echo "常用流程:"
	@echo "  make swagger    # 修改注解后更新文档"
	@echo "  make run        # 编译并运行"
	@echo "  make deploy     # 打包部署文件"
