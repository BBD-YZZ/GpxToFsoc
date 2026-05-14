package alert

import (
	"errors"
	"sync"
	"time"
)

// AlertManager 告警管理器
type AlertManager struct {
	mu         sync.RWMutex
	rules      []*AlertRule
	notifiers  []Notifier
	alertCache map[string]*AlertCache
}

// AlertRule 告警规则
type AlertRule struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Metric      string        `json:"metric"`
	Operator    string        `json:"operator"` // >, <, >=, <=, ==, !=
	Threshold   float64       `json:"threshold"`
	Duration    time.Duration `json:"duration"` // 持续时间
	Enabled     bool          `json:"enabled"`
	Severity    AlertSeverity `json:"severity"`
}

// AlertSeverity 告警级别
type AlertSeverity string

const (
	SeverityCritical AlertSeverity = "critical"
	SeverityWarning  AlertSeverity = "warning"
	SeverityInfo     AlertSeverity = "info"
)

// AlertCache 告警缓存，用于去重和抑制
type AlertCache struct {
	LastTriggered time.Time
	Count         int
}

// Notifier 通知器接口
type Notifier interface {
	Send(alert *Alert) error
	GetType() string
}

// Alert 告警信息
type Alert struct {
	RuleID    string        `json:"rule_id"`
	RuleName  string        `json:"rule_name"`
	Metric    string        `json:"metric"`
	Value     float64       `json:"value"`
	Threshold float64       `json:"threshold"`
	Operator  string        `json:"operator"`
	Severity  AlertSeverity `json:"severity"`
	Message   string        `json:"message"`
	Timestamp time.Time     `json:"timestamp"`
}

// NewAlertManager 创建告警管理器
func NewAlertManager() *AlertManager {
	return &AlertManager{
		rules:      make([]*AlertRule, 0),
		notifiers:  make([]Notifier, 0),
		alertCache: make(map[string]*AlertCache),
	}
}

// AddRule 添加告警规则
func (am *AlertManager) AddRule(rule *AlertRule) {
	am.mu.Lock()
	defer am.mu.Unlock()

	rule.ID = generateID()
	am.rules = append(am.rules, rule)
}

// RemoveRule 移除告警规则
func (am *AlertManager) RemoveRule(ruleID string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	for i, rule := range am.rules {
		if rule.ID == ruleID {
			am.rules = append(am.rules[:i], am.rules[i+1:]...)
			return nil
		}
	}

	return errors.New("rule not found")
}

// GetRules 获取所有规则
func (am *AlertManager) GetRules() []*AlertRule {
	am.mu.RLock()
	defer am.mu.RUnlock()

	return am.rules
}

// AddNotifier 添加通知器
func (am *AlertManager) AddNotifier(notifier Notifier) {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.notifiers = append(am.notifiers, notifier)
}

// Evaluate 评估指标是否触发告警
func (am *AlertManager) Evaluate(metric string, value float64) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	for _, rule := range am.rules {
		if !rule.Enabled || rule.Metric != metric {
			continue
		}

		if am.matchesRule(rule, value) {
			am.triggerAlert(rule, value)
		}
	}
}

// matchesRule 检查指标是否匹配规则
func (am *AlertManager) matchesRule(rule *AlertRule, value float64) bool {
	switch rule.Operator {
	case ">":
		return value > rule.Threshold
	case "<":
		return value < rule.Threshold
	case ">=":
		return value >= rule.Threshold
	case "<=":
		return value <= rule.Threshold
	case "==":
		return value == rule.Threshold
	case "!=":
		return value != rule.Threshold
	default:
		return false
	}
}

// triggerAlert 触发告警
func (am *AlertManager) triggerAlert(rule *AlertRule, value float64) {
	cacheKey := rule.ID

	am.mu.Lock()
	cache, exists := am.alertCache[cacheKey]
	if !exists {
		cache = &AlertCache{}
		am.alertCache[cacheKey] = cache
	}

	// 检查是否需要触发告警（去重）
	now := time.Now()
	if now.Sub(cache.LastTriggered) < rule.Duration {
		am.mu.Unlock()
		return
	}

	cache.LastTriggered = now
	cache.Count++
	am.mu.Unlock()

	alert := &Alert{
		RuleID:    rule.ID,
		RuleName:  rule.Name,
		Metric:    rule.Metric,
		Value:     value,
		Threshold: rule.Threshold,
		Operator:  rule.Operator,
		Severity:  rule.Severity,
		Message:   buildAlertMessage(rule, value),
		Timestamp: now,
	}

	// 发送告警通知
	am.sendNotifications(alert)
}

// sendNotifications 发送告警通知
func (am *AlertManager) sendNotifications(alert *Alert) {
	for _, notifier := range am.notifiers {
		go func(n Notifier) {
			if err := n.Send(alert); err != nil {
				// 日志记录发送失败
			}
		}(notifier)
	}
}

// buildAlertMessage 构建告警消息
func buildAlertMessage(rule *AlertRule, value float64) string {
	return "[" + string(rule.Severity) + "] " + rule.Name + ": " +
		rule.Metric + " " + rule.Operator + " " +
		string(rune(rule.Threshold)) + " (current: " + string(rune(value)) + ")"
}

// generateID 生成唯一ID
func generateID() string {
	return time.Now().Format("20060102150405") + "_" + string(rune(time.Now().UnixNano()%1000000))
}
