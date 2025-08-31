package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/fingergohappy/tmux-ai/internal/ai"
	"github.com/fingergohappy/tmux-ai/config"
)

// ChatModel 聊天界面模型
type ChatModel struct {
	viewport viewport.Model
	textarea textarea.Model
	aiClient ai.Client
	messages []Message
	err      error
	loading  bool
	ready    bool
}

// Message 聊天消息
type Message struct {
	Role    string
	Content string
	Time    string
}

// NewChatModel 创建聊天界面模型
func NewChatModel() (*ChatModel, error) {
	// 创建AI客户端
	aiClient, err := ai.Factory(&config.GlobalConfig.AI)
	if err != nil {
		return nil, fmt.Errorf("创建AI客户端失败: %w", err)
	}

	ta := textarea.New()
	ta.Placeholder = "输入你的问题..."
	ta.Focus()

	ta.Prompt = "┃ "
	ta.CharLimit = 400

	ta.SetWidth(40)
	ta.SetHeight(3)

	// 移除光标行样式
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()

	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false)

	vp := viewport.New(30, 5)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62"))

	return &ChatModel{
		textarea: ta,
		viewport: vp,
		aiClient: aiClient,
		messages: []Message{},
		err:      nil,
		loading:  false,
		ready:    false,
	}, nil
}

// Init 初始化模型
func (m ChatModel) Init() tea.Cmd {
	return textarea.Blink
}

// Update 更新模型
func (m ChatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			if !m.loading {
				m.loading = true
				userInput := m.textarea.Value()
				if strings.TrimSpace(userInput) != "" {
					m.messages = append(m.messages, Message{
						Role:    "user",
						Content: userInput,
						Time:    "now",
					})
					m.textarea.SetValue("")
					m.updateViewport()
					return m, m.sendToAI(userInput)
				}
			}

	case tea.WindowSizeMsg:
		if !m.ready {
			// 设置视口和文本框的尺寸
			m.viewport.Width = msg.Width - 4
			m.viewport.Height = msg.Height - m.textarea.Height - 4
			m.textarea.SetWidth(msg.Width - 4)
			m.ready = true
		}

	case AIResponseMsg:
		m.loading = false
		if msg.Error != nil {
			m.err = msg.Error
		} else {
			m.messages = append(m.messages, Message{
				Role:    "assistant",
				Content: msg.Response,
				Time:    "now",
			})
			m.updateViewport()
		}
	}

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.updateViewport()

	return m, tea.Batch(tiCmd, vpCmd)
}

// View 渲染视图
func (m ChatModel) View() string {
	if !m.ready {
		return "\n  初始化中...\n\n"
	}

	return fmt.Sprintf(
		"%s\n\n%s",
		m.viewport.View(),
		m.textarea.View(),
	) + "\n\n"
}

// updateViewport 更新视口内容
func (m ChatModel) updateViewport() (viewport.Model, tea.Cmd) {
	var content strings.Builder
	for _, msg := range m.messages {
		if msg.Role == "user" {
			content.WriteString("👤 你: " + msg.Content + "\n\n")
		} else {
			content.WriteString("🤖 AI: " + msg.Content + "\n\n")
		}
	}

	if m.loading {
		content.WriteString("🤖 AI: 正在思考中...\n\n")
	}

	if m.err != nil {
		content.WriteString("❌ 错误: " + m.err.Error() + "\n\n")
	}

	m.viewport.SetContent(content.String())
	m.viewport.GotoBottom()

	return m.viewport, viewport.Sync(m.viewport)
}

// sendToAI 发送消息到AI
func (m ChatModel) sendToAI(message string) tea.Cmd {
	return func() tea.Msg {
		response, err := m.aiClient.Chat(message)
		return AIResponseMsg{Response: response, Error: err}
	}
}

// AIResponseMsg AI响应消息
type AIResponseMsg struct {
	Response string
	Error    error
}
