package alert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"time"
)

// EmailNotifier 邮件通知器
type EmailNotifier struct {
	SMTPHost     string
	SMTPPort     int
	Username     string
	Password     string
	From         string
	To           []string
}

// NewEmailNotifier 创建邮件通知器
func NewEmailNotifier(smtpHost string, smtpPort int, username, password, from string, to []string) *EmailNotifier {
	return &EmailNotifier{
		SMTPHost: smtpHost,
		SMTPPort: smtpPort,
		Username: username,
		Password: password,
		From:     from,
		To:       to,
	}
}

// Send 发送邮件通知
func (en *EmailNotifier) Send(alert *Alert) error {
	subject := "[" + string(alert.Severity) + "] " + alert.RuleName
	body := fmt.Sprintf(`告警信息：
规则ID: %s
规则名称: %s
指标: %s
当前值: %f
阈值: %f
操作符: %s
级别: %s
时间: %s

消息: %s`,
		alert.RuleID, alert.RuleName, alert.Metric,
		alert.Value, alert.Threshold, alert.Operator,
		alert.Severity, alert.Timestamp.Format(time.RFC3339),
		alert.Message)

	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		en.From,
		joinStrings(en.To, ","),
		subject,
		body))

	addr := fmt.Sprintf("%s:%d", en.SMTPHost, en.SMTPPort)
	auth := smtp.PlainAuth("", en.Username, en.Password, en.SMTPHost)

	return smtp.SendMail(addr, auth, en.From, en.To, msg)
}

// GetType 获取通知器类型
func (en *EmailNotifier) GetType() string {
	return "email"
}

// DingTalkNotifier 钉钉通知器
type DingTalkNotifier struct {
	WebhookURL string
}

// NewDingTalkNotifier 创建钉钉通知器
func NewDingTalkNotifier(webhookURL string) *DingTalkNotifier {
	return &DingTalkNotifier{
		WebhookURL: webhookURL,
	}
}

// Send 发送钉钉通知
func (dn *DingTalkNotifier) Send(alert *Alert) error {
	message := map[string]interface{}{
		"msgtype": "text",
		"text": map[string]string{
			"content": fmt.Sprintf("【%s】%s\n\n指标: %s\n当前值: %f\n阈值: %f\n时间: %s",
				alert.Severity, alert.RuleName, alert.Metric,
				alert.Value, alert.Threshold, alert.Timestamp.Format(time.RFC3339)),
		},
	}

	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	resp, err := http.Post(dn.WebhookURL, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("dingtalk webhook returned status code %d", resp.StatusCode)
	}

	return nil
}

// GetType 获取通知器类型
func (dn *DingTalkNotifier) GetType() string {
	return "dingtalk"
}

// WebhookNotifier Webhook通知器
type WebhookNotifier struct {
	URL     string
	Headers map[string]string
}

// NewWebhookNotifier 创建Webhook通知器
func NewWebhookNotifier(url string, headers map[string]string) *WebhookNotifier {
	return &WebhookNotifier{
		URL:     url,
		Headers: headers,
	}
}

// Send 发送Webhook通知
func (wn *WebhookNotifier) Send(alert *Alert) error {
	data, err := json.Marshal(alert)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", wn.URL, bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	for key, value := range wn.Headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("webhook returned status code %d", resp.StatusCode)
	}

	return nil
}

// GetType 获取通知器类型
func (wn *WebhookNotifier) GetType() string {
	return "webhook"
}

// joinStrings 连接字符串数组
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}