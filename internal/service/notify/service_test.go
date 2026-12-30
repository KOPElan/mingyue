package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestNotifyEmitCooldownAndWebhook(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}
	defer st.Close()

	received := make(chan string, 3)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		received <- string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ctx := context.Background()
	_, err = st.SaveAlertSettings(ctx, store.AlertSettings{
		Enabled:           true,
		CPUThreshold:      85,
		MemThreshold:      90,
		DiskThreshold:     90,
		NotifyCronFailure: true,
		WebhookType:       "feishu",
		WebhookURL:        srv.URL,
		CooldownMin:       10,
	})
	if err != nil {
		t.Fatalf("SaveAlertSettings: %v", err)
	}

	svc := NewService(st, nil)
	msg, err := svc.SendTest(ctx)
	if err != nil {
		t.Fatalf("SendTest: %v", err)
	}
	if !strings.Contains(msg, "Webhook") {
		t.Errorf("unexpected test message: %q", msg)
	}
	if receivedBody := <-received; !strings.Contains(receivedBody, `"msg_type":"text"`) {
		t.Errorf("expected feishu payload, got %q", receivedBody)
	}

	// Verify cooldown deduplication.
	svc.EmitWithCooldown(ctx, "metric.cpu", "warning", "system", "CPU High", "92%", "monitor", time.Minute)
	svc.EmitWithCooldown(ctx, "metric.cpu", "warning", "system", "CPU High", "95%", "monitor", time.Minute)

	items, unread, err := st.ListNotifications(ctx, 20)
	if err != nil {
		t.Fatalf("ListNotifications: %v", err)
	}
	if len(items) != 2 || unread != 2 {
		t.Fatalf("expected 2 notifications (1 test + 1 deduplicated cpu), got len=%d unread=%d", len(items), unread)
	}

	// Verify EmitWithLink persists jump link cleanly.
	rec, err := svc.EmitWithLink(ctx, "warning", "agent", "任务 #7 等待审批", "请求执行测试命令", "agents", "/apps/agents?task=7")
	if err != nil {
		t.Fatalf("EmitWithLink: %v", err)
	}
	if rec.Link != "/apps/agents?task=7" {
		t.Fatalf("expected returned link /apps/agents?task=7, got %q", rec.Link)
	}
	items, _, err = st.ListNotifications(ctx, 20)
	if err != nil {
		t.Fatalf("ListNotifications after EmitWithLink: %v", err)
	}
	if items[0].Link != "/apps/agents?task=7" {
		t.Fatalf("expected persisted link /apps/agents?task=7, got %q", items[0].Link)
	}
}
