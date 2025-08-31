package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fingergohappy/tmux-ai/internal/ui"
	"github.com/spf13/cobra"
)

var (
	// 根命令
	rootCmd = &cobra.Command{
		Use:   "tmux-ai",
		Short: "一个基于bubbletea的命令行AI助手, 可与tmux交互",
		Long: `tmux-ai 是一个智能的命令行AI助手, 主要功能包括:

1. 配置AI接口 - 支持OpenAI, Anthropic等主流AI服务
2. 通过bubbletea与AI交互 - 提供美观的TUI界面
3. 与tmux集成 - 根据AI回复自动执行tmux命令

启动后, 所有功能都在TUI界面中操作.`,
		Version: "1.0.0",
		Run: func(cmd *cobra.Command, args []string) {
			if err := startUI(); err != nil {
				fmt.Printf("启动界面失败: %v\n", err)
				os.Exit(1)
			}
		},
	}
)

// Execute 执行根命令
func Execute() error {
	return rootCmd.Execute()
}

// startUI 启动主界面
func startUI() error {
	// 创建聊天界面模型
	model, err := ui.NewChatModel()
	if err != nil {
		return fmt.Errorf("创建界面失败: %w", err)
	}

	// 启动bubbletea程序
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("运行界面失败: %w", err)
	}

	return nil
}
