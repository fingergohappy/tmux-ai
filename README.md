# tmux-ai

一个基于 bubbletea 构建的命令行 AI 助手, 主要功能是与 AI 交互并根据 AI 的回复与 tmux 进行交互.

## 功能特性

- 🚀 **AI 接口配置** - 支持 OpenAI, Anthropic 等主流 AI 服务
- 💬 **美观的 TUI 界面** - 基于 bubbletea 的现代化命令行界面
- 🔧 **tmux 集成** - 根据 AI 回复自动执行 tmux 命令
- ⚙️ **灵活配置** - 支持多种 AI 提供商和模型

## 项目结构

```
tmux-ai/
├── cmd/           # 命令行入口
│   └── root.go    # 主命令
├── config/        # 配置管理
│   └── config.go  # 配置结构和初始化
├── ai/            # AI 客户端
│   └── client.go  # AI 接口客户端实现
├── ui/            # 用户界面
│   └── chat.go    # 基于 bubbletea 的主界面
├── tmux/          # tmux 集成
│   └── executor.go # tmux 命令执行器
├── main.go        # 程序入口
├── go.mod         # Go 模块文件
├── Makefile       # 构建脚本
└── README.md      # 项目说明
```

## 快速开始

### 前置要求

- Go 1.25+
- tmux (可选, 用于 tmux 集成功能)

### 安装

1. 克隆项目

```bash
git clone https://github.com/fingergohappy/tmux-ai.git
cd tmux-ai
```

2. 安装依赖

```bash
make deps
```

3. 构建项目

```bash
make build
```

4. 运行项目

```bash
make run
```

### 配置

首次运行会自动创建配置文件在 `~/.tmux-ai/config.yaml`:

```yaml
ai:
  provider: "openai" # AI提供商: openai, anthropic, local
  api_key: "your-api-key" # API密钥
  base_url: "https://api.openai.com/v1" # API基础URL
  model: "gpt-3.5-turbo" # 使用的模型
```

### 使用方法

启动程序后, 所有功能都在 TUI 界面中操作:

```bash
tmux-ai
```

程序会启动一个美观的 TUI 界面, 你可以:

- 与 AI 进行对话
- 配置 AI 接口参数
- 执行 tmux 相关操作

## 开发

### 开发模式运行

```bash
make dev
```

### 运行测试

```bash
make test
```

### 清理构建文件

```bash
make clean
```

## 技术栈

- **Go** - 主要编程语言
- **bubbletea** - TUI 框架
- **cobra** - 命令行框架
- **viper** - 配置管理
- **lipgloss** - 样式库

## 贡献

欢迎提交 Issue 和 Pull Request!

## 许可证

MIT License
