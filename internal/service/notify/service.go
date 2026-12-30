package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/platform"
	"github.com/KOPElan/mingyue/internal/store"
)

// Event describes an alert for the shared notification center. Keep private
// content in the source app. Key is internal and optional, scoped to Source.
type Event struct {
	Key      string `json:"-"`
	Level    string
	Category string
	Title    string
	Message  string
	Source   string
	Link     string
}

// Service persists in-app notifications, pushes real-time SSE alerts, and forwards webhooks.
type Service struct {
	store      *store.Store
	hub        *events.Hub
	httpClient *http.Client
	mu         sync.Mutex
	lastFired  map[string]time.Time
}

// NewService creates a notification & alerting coordinator.
func NewService(st *store.Store, hub *events.Hub) *Service {
	return &Service{
		store:      st,
		hub:        hub,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		lastFired:  make(map[string]time.Time),
	}
}

// Emit stores a notification, broadcasts it via SSE, and asynchronously dispatches any configured webhook.
func (s *Service) Emit(ctx context.Context, level, category, title, message, source string) (*store.Notification, error) {
	return s.EmitWithLink(ctx, level, category, title, message, source, "")
}

// EmitWithLink stores a notification with an optional internal jump link, broadcasts it via SSE, and dispatches webhooks.
func (s *Service) EmitWithLink(ctx context.Context, level, category, title, message, source, link string) (*store.Notification, error) {
	return s.Publish(ctx, Event{
		Level: level, Category: category, Title: title, Message: message, Source: source, Link: link,
	})
}

// Publish persists an event before fan-out. Retrying a retained keyed event
// returns the existing notification without another SSE event or webhook.
func (s *Service) Publish(ctx context.Context, event Event) (*store.Notification, error) {
	if s == nil || s.store == nil {
		return nil, nil
	}
	rec, inserted, err := s.store.CreateNotificationOnce(ctx, store.Notification{
		Level:    event.Level,
		Category: event.Category,
		Title:    event.Title,
		Message:  event.Message,
		Source:   event.Source,
		Link:     event.Link,
	}, event.Key)
	if err != nil || !inserted {
		return rec, err
	}
	if s.hub != nil && s.hub.SubscriberCount() > 0 {
		s.hub.Publish("notification.created", rec)
	}

	if cfg, err := s.store.GetAlertSettings(ctx); err == nil && cfg.Enabled && cfg.WebhookURL != "" {
		go func(n store.Notification, c store.AlertSettings) {
			wctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = s.sendWebhook(wctx, c, n)
		}(*rec, cfg)
	}
	return rec, nil
}

// EmitWithCooldown triggers a notification at most once per CooldownMin for a given ruleKey.
func (s *Service) EmitWithCooldown(ctx context.Context, ruleKey, level, category, title, message, source string, cooldown time.Duration) {
	s.EmitWithCooldownLink(ctx, ruleKey, level, category, title, message, source, "", cooldown)
}

// EmitWithCooldownLink triggers a notification with an optional jump link at most once per cooldown for ruleKey.
func (s *Service) EmitWithCooldownLink(ctx context.Context, ruleKey, level, category, title, message, source, link string, cooldown time.Duration) {
	if s == nil || s.store == nil {
		return
	}
	if cooldown <= 0 {
		cooldown = 15 * time.Minute
	}
	now := time.Now()
	s.mu.Lock()
	if prev, ok := s.lastFired[ruleKey]; ok && now.Sub(prev) < cooldown {
		s.mu.Unlock()
		return
	}
	s.lastFired[ruleKey] = now
	s.mu.Unlock()

	_, _ = s.EmitWithLink(ctx, level, category, title, message, source, link)
}

// EvaluateSnapshot inspects a live SystemSnapshot against configured CPU/Memory/Disk alert thresholds.
func (s *Service) EvaluateSnapshot(ctx context.Context, snap platform.SystemSnapshot) {
	if s == nil || s.store == nil {
		return
	}
	cfg, err := s.store.GetAlertSettings(ctx)
	if err != nil || !cfg.Enabled {
		return
	}
	cooldown := time.Duration(cfg.CooldownMin) * time.Minute

	if cfg.CPUThreshold > 0 && snap.CPUPercent >= cfg.CPUThreshold {
		s.EmitWithCooldownLink(
			ctx, "metric.cpu", "warning", "system",
			fmt.Sprintf("CPU 使用率告警 (%.1f%%)", snap.CPUPercent),
			fmt.Sprintf("主机 %s 当前 CPU 占用 %.1f%%，已超过阈值 %.0f%%（Load: %.2f）。", snap.Hostname, snap.CPUPercent, cfg.CPUThreshold, snap.Load1),
			"monitor", "/apps/ops", cooldown,
		)
	}
	if cfg.MemThreshold > 0 && snap.MemPercent >= cfg.MemThreshold {
		s.EmitWithCooldownLink(
			ctx, "metric.mem", "warning", "system",
			fmt.Sprintf("内存使用率告警 (%.1f%%)", snap.MemPercent),
			fmt.Sprintf("主机 %s 当前内存占用 %.1f%%，已超过阈值 %.0f%%。", snap.Hostname, snap.MemPercent, cfg.MemThreshold),
			"monitor", "/apps/ops", cooldown,
		)
	}
	if cfg.DiskThreshold > 0 && snap.DiskPercent >= cfg.DiskThreshold {
		s.EmitWithCooldownLink(
			ctx, "metric.disk", "error", "storage",
			fmt.Sprintf("磁盘空间告警 (%s · %.1f%%)", snap.DiskMount, snap.DiskPercent),
			fmt.Sprintf("挂载点 %s 使用率已达 %.1f%%，超过阈值 %.0f%%，请及时清理空间。", snap.DiskMount, snap.DiskPercent, cfg.DiskThreshold),
			"monitor", "/apps/disks", cooldown,
		)
	}
}

// NotifyCronFailure fires an alert when a scheduled job fails and cron failure alerts are enabled.
func (s *Service) NotifyCronFailure(ctx context.Context, task store.CronTask, run store.CronRun) {
	if s == nil || s.store == nil {
		return
	}
	cfg, err := s.store.GetAlertSettings(ctx)
	if err != nil || !cfg.Enabled || !cfg.NotifyCronFailure {
		return
	}
	var key string
	if run.ID > 0 {
		key = fmt.Sprintf("run:%d:failed", run.ID)
	}
	_, _ = s.Publish(ctx, Event{
		Key:      key,
		Level:    "error",
		Category: "cron",
		Title:    fmt.Sprintf("计划任务 #%d 执行失败", task.ID),
		Message:  fmt.Sprintf("退出码 %d，耗时 %d ms。请在计划任务中查看运行日志。", run.ExitCode, run.DurationMs),
		Source:   "cron",
		Link:     "/apps/cron",
	})
}

// SendTest emits a test notification and synchronously verifies the configured webhook if present.
func (s *Service) SendTest(ctx context.Context) (string, error) {
	if s == nil || s.store == nil {
		return "", fmt.Errorf("通知服务未初始化")
	}
	rec, err := s.store.CreateNotification(ctx, store.Notification{
		Level:    "info",
		Category: "test",
		Title:    "明月 MingYue 测试通知",
		Message:  "这是一条来自 MingYue 通知中心的测试消息，用于验证站内提醒与 Webhook 转发通道。",
		Source:   "manual-test",
	})
	if err != nil {
		return "", err
	}
	if s.hub != nil && s.hub.SubscriberCount() > 0 {
		s.hub.Publish("notification.created", rec)
	}

	cfg, err := s.store.GetAlertSettings(ctx)
	if err != nil || cfg.WebhookURL == "" {
		return "已发送站内测试通知（未配置外部 Webhook URL）", nil
	}
	if err := s.sendWebhook(ctx, cfg, *rec); err != nil {
		return "", fmt.Errorf("站内通知已记录，但 Webhook 推送失败: %w", err)
	}
	return "站内通知与外部 Webhook 均推送成功！", nil
}

// BuildWebhookPayload formats a notification for the selected target platform.
func BuildWebhookPayload(webhookType string, n store.Notification) ([]byte, error) {
	fullText := fmt.Sprintf("[%s] %s\n%s", strings.ToUpper(n.Level), n.Title, n.Message)
	var body any
	switch strings.ToLower(strings.TrimSpace(webhookType)) {
	case "feishu":
		body = map[string]any{
			"msg_type": "text",
			"content": map[string]string{
				"text": fullText,
			},
		}
	case "wecom":
		body = map[string]any{
			"msgtype": "text",
			"text": map[string]string{
				"content": fullText,
			},
		}
	case "discord":
		body = map[string]any{
			"content": fmt.Sprintf("**%s**\n%s", n.Title, n.Message),
		}
	case "gotify":
		prio := 5
		if n.Level == "error" {
			prio = 8
		}
		body = map[string]any{
			"title":    n.Title,
			"message":  n.Message,
			"priority": prio,
		}
	default:
		body = map[string]any{
			"source":    "mingyue",
			"level":     n.Level,
			"category":  n.Category,
			"title":     n.Title,
			"message":   n.Message,
			"timestamp": n.CreatedAt,
		}
	}
	return json.Marshal(body)
}

func (s *Service) sendWebhook(ctx context.Context, cfg store.AlertSettings, n store.Notification) error {
	if !strings.HasPrefix(cfg.WebhookURL, "http://") && !strings.HasPrefix(cfg.WebhookURL, "https://") {
		return fmt.Errorf("无效的 Webhook URL")
	}
	payload, err := BuildWebhookPayload(cfg.WebhookType, n)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebhookURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "MingYue-Alert/3")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}
