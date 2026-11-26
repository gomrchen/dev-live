.PHONY: deps fmt vet lint test build run check clean help
.DEFAULT_GOAL := help

MODULE := go_source
BINARY := $(shell pwd)/bin/go_server
ENTRY  := cmd/main.go

# 帮助
help: ## 显示可用命令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 安装依赖
deps: ## 下载并整理依赖
	@go mod tidy

# 格式化
fmt: ## 格式化源码（gofmt + goimports）
	@which goimports > /dev/null 2>&1 || go install golang.org/x/tools/cmd/goimports@latest
	@gofmt -w .
	@goimports -w cmd api controller service logic dao model router
	@echo "[fmt] formatted"

# 静态检查
vet: ## 运行 go vet
	@go vet ./...
	@echo "[vet] passed"

# lint（需安装 golangci-lint）
lint: ## 运行 golangci-lint 检查规范
	@if command -v golangci-lint > /dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "[lint] golangci-lint 未安装，请先安装：https://golangci-lint.run/usage/install/"; \
		exit 1; \
	fi

# 单元测试
test: ## 运行单元测试（含竞态检测）
	@go test ./... -race -v -count=1

# 整套检查（提交前必跑）
check: fmt vet test ## 提交前完整检查：格式化 + vet + 单测
	@echo "[check] all passed"

# 构建
build: vet ## 编译二进制
	@mkdir -p bin
	@go build -o $(BINARY) $(ENTRY)
	@echo "[build] binary: $(BINARY)"

# 运行（开发模式）
run: fmt vet ## 启动开发服务（自动格式化与 vet 后运行）
	@go run $(ENTRY)

# 清理
clean: ## 清理构建产物与运行时缓存
	@rm -rf bin
	@go clean -cache
	@echo "[clean] done"
