package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构体
type Config struct {
	Monitor MonitorConfig `json:"monitor"`
	Webhook WebhookConfig `json:"webhook"`
}

// MonitorConfig 监测配置
type MonitorConfig struct {
	TargetsFile   string `json:"targetsfile"`
	CheckInterval int    `json:"checkinterval"`
	MaxRetries    int    `json:"maxretries"`
	RetryInterval int    `json:"retryinterval"`
	PingTimeout   int    `json:"pingtimeout"`
}

// WebhookConfig Webhook配置
type WebhookConfig struct {
	URL     string `mapstructure:"url"`
	Timeout int    `mapstructure:"timeout"`
}

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	// 从 YAML 文件读取内容
	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("读取文件失败: %v", err)
	}

	var config Config
	// 将 YAML 内容解析到结构体
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	return &config, nil
}

// LoadTargets 加载目标列表文件
func LoadTargets(filePath string) ([]string, error) {
	// 读取文件内容
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取目标文件失败: %w", err)
	}

	// 按行分割并过滤空行
	lines := strings.Split(string(content), "\n")
	var targets []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			targets = append(targets, line)
		}
	}

	if len(targets) == 0 {
		return nil, fmt.Errorf("目标文件为空")
	}

	return targets, nil
}
