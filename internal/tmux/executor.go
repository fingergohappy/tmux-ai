package tmux

import (
	"fmt"
	"os/exec"
	"strings"
)

// Executor tmux执行器
type Executor struct{}

// NewExecutor 创建tmux执行器
func NewExecutor() *Executor {
	return &Executor{}
}

// ExecuteCommand 执行tmux命令
func (e *Executor) ExecuteCommand(command string) error {
	// 解析命令
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return fmt.Errorf("空命令")
	}

	// 检查是否是tmux命令
	if parts[0] != "tmux" {
		// 如果不是tmux命令, 尝试在tmux会话中执行
		parts = append([]string{"tmux", "send-keys"}, parts...)
		parts = append(parts, "Enter")
	}

	// 执行命令
	cmd := exec.Command(parts[0], parts[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("执行tmux命令失败: %w, 输出: %s", err, string(output))
	}

	return nil
}

// CreateSession 创建新的tmux会话
func (e *Executor) CreateSession(sessionName string) error {
	cmd := exec.Command("tmux", "new-session", "-d", "-s", sessionName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("创建tmux会话失败: %w", err)
	}
	return nil
}

// SwitchToSession 切换到指定会话
func (e *Executor) SwitchToSession(sessionName string) error {
	cmd := exec.Command("tmux", "switch-client", "-t", sessionName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("切换到tmux会话失败: %w", err)
	}
	return nil
}

// ListSessions 列出所有tmux会话
func (e *Executor) ListSessions() ([]string, error) {
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("列出tmux会话失败: %w", err)
	}

	sessions := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(sessions) == 1 && sessions[0] == "" {
		return []string{}, nil
	}

	return sessions, nil
}

// SendKeys 向当前tmux会话发送按键
func (e *Executor) SendKeys(keys string) error {
	cmd := exec.Command("tmux", "send-keys", keys)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("发送按键失败: %w", err)
	}
	return nil
}

// SplitWindow 分割窗口
func (e *Executor) SplitWindow(direction string) error {
	var splitCmd string
	switch direction {
	case "horizontal", "h":
		splitCmd = "split-window"
	case "vertical", "v":
		splitCmd = "split-window"
		splitArgs := []string{"split-window", "-h"}
		cmd := exec.Command("tmux", splitArgs...)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("分割窗口失败: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("不支持的分割方向: %s", direction)
	}

	cmd := exec.Command("tmux", splitCmd)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("分割窗口失败: %w", err)
	}
	return nil
}
