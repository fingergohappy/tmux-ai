package main

import (
	"fmt"
	"os"

	"github.com/fingergohappy/tmux-ai/cmd"
	"github.com/fingergohappy/tmux-ai/config"
)

func main() {
	// 初始化配置
	if err := config.Init(); err != nil {
		fmt.Printf("配置初始化失败: %v\n", err)
		os.Exit(1)
	}

	// 执行根命令
	if err := cmd.Execute(); err != nil {
		fmt.Printf("命令执行失败: %v\n", err)
		os.Exit(1)
	}
}
