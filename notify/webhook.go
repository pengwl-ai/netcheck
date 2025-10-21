package notify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

)

// WebhookMessage webhook消息结构
type WebhookMessage struct {
	MsgType string `json:"msgtype"`
	Text    Text   `json:"text"`
}

// Text 文本内容结构
type Text struct {
	Content string `json:"content"`
}

// WebhookNotifier webhook通知器
type WebhookNotifier struct {
	URL     string
	Timeout time.Duration
	Client  *http.Client
}

// NewWebhookNotifier 创建新的webhook通知器
func NewWebhookNotifier(url string, timeout int) *WebhookNotifier {
	return &WebhookNotifier{
		URL:     url,
		Timeout: time.Duration(timeout) * time.Second,
		Client: &http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		},
	}
}

// SendNotification 发送通知
func (wn *WebhookNotifier) SendNotification(target string) error {
	// 构建消息内容
	message := WebhookMessage{
		MsgType: "text",
		Text: Text{
			Content: fmt.Sprintf("地址:(%s) 探测异常", target),
		},
	}

	// 序列化JSON
	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("序列化JSON失败: %w", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequest("POST", wn.URL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建HTTP请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := wn.Client.Do(req)
	if err != nil {
		return fmt.Errorf("发送HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("webhook请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	return nil
}