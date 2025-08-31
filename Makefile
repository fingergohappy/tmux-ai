.PHONY: build run clean test install deps help

# 项目名称
PROJECT_NAME := tmux-ai

# 构建目标
build:
	@echo "构建 $(PROJECT_NAME)..."
	go build -o bin/$(PROJECT_NAME) .

# 运行项目
run: build
	@echo "运行 $(PROJECT_NAME)..."
	./bin/$(PROJECT_NAME)

# 安装依赖
deps:
	@echo "安装依赖..."
	go mod tidy
	go mod download

# 清理构建文件
clean:
	@echo "清理构建文件..."
	rm -rf bin/
	go clean

# 运行测试
test:
	@echo "运行测试..."
	go test ./...

# 安装到系统
install: build
	@echo "安装 $(PROJECT_NAME)..."
	cp bin/$(PROJECT_NAME) /usr/local/bin/

# 开发模式运行
dev:
	@echo "开发模式运行..."
	go run .

# 显示帮助
help:
	@echo "可用的命令:"
	@echo "  build   - 构建项目"
	@echo "  run     - 构建并运行项目"
	@echo "  dev     - 开发模式运行"
	@echo "  deps    - 安装依赖"
	@echo "  test    - 运行测试"
	@echo "  clean   - 清理构建文件"
	@echo "  install - 安装到系统"
	@echo "  help    - 显示此帮助信息"
