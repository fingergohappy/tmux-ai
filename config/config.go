package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config 应用配置结构
type Config struct {
	AI AIConfig `mapstructure:"ai"`
}

// AIConfig AI接口配置
type AIConfig struct {
	Provider string `mapstructure:"provider"` // AI提供商: openai, anthropic, local
	APIKey   string `mapstructure:"api_key"`  // API密钥
	BaseURL  string `mapstructure:"base_url"` // API基础URL
	Model    string `mapstructure:"model"`    // 使用的模型
}

var (
	// 全局配置实例
	GlobalConfig *Config
	// 配置文件路径
	configPath string
)

// Init 初始化配置
func Init() error {
	// 获取用户主目录
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("获取用户主目录失败: %w", err)
	}

	// 设置配置文件路径
	configDir := filepath.Join(homeDir, ".tmux-ai")
	configPath = filepath.Join(configDir, "config.yaml")

	// 创建配置目录
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// 设置viper配置
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")
	viper.SetConfigName("config")

	// 设置默认值
	setDefaults()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件不存在, 创建默认配置
			if err := createDefaultConfig(); err != nil {
				return fmt.Errorf("创建默认配置文件失败: %w", err)
			}
		} else {
			return fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	// 解析配置到结构体
	GlobalConfig = &Config{}
	if err := viper.Unmarshal(GlobalConfig); err != nil {
		return fmt.Errorf("解析配置文件失败: %w", err)
	}

	return nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	viper.SetDefault("ai.provider", "openai")
	viper.SetDefault("ai.model", "gpt-3.5-turbo")
	viper.SetDefault("ai.base_url", "https://api.openai.com/v1")
}

// createDefaultConfig 创建默认配置文件
func createDefaultConfig() error {
	// 设置默认值
	setDefaults()

	// 写入配置文件
	return viper.WriteConfigAs(configPath)
}

// Save 保存配置到文件
func Save() error {
	return viper.WriteConfigAs(configPath)
}

// GetConfigPath 获取配置文件路径
func GetConfigPath() string {
	return configPath
}
