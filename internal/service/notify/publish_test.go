package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/store"
)

type webhookRecorder chan string

func (c webhookRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	c <- string(body)
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

func TestPublishDeduplicatesFanOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st, err := store.Open(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if _, err := st.SaveAlertSettings(ctx, store.AlertSettings{
			Enabled: true, WebhookURL: "https://example.invalid",
		}); err != nil {
			t.Fatal(err)
		}

		hub := events.NewHub()
		rec := httptest.NewRecorder()
		go hub.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil))
		synctest.Wait()

		svc := NewService(st, hub)
		hooks := make(webhookRecorder, 2)
		svc.httpClient.Transport = hooks
		event := Event{Key: "internal-key", Source: "test", Title: "Hello"}
		first, err := svc.Publish(ctx, event)
		if err != nil {
			t.Fatal(err)
		}
		again, err := svc.Publish(ctx, event)
		if err != nil || *again != *first {
			t.Fatalf("replay returned %+v, err=%v", again, err)
		}
		synctest.Wait()
		stream := rec.Body.String()
		if strings.Count(stream, "event: notification.created") != 1 || strings.Contains(stream, event.Key) {
			t.Fatalf("unexpected SSE stream: %s", stream)
		}
		if len(hooks) != 1 {
			t.Fatalf("got %d webhooks, want 1", len(hooks))
		}
		if body := <-hooks; !strings.Contains(body, event.Title) || strings.Contains(body, event.Key) {
			t.Fatalf("unexpected webhook body: %s", body)
		}
	})
}

func TestNotifyCronFailureOncePerRun(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := t.Context()
	svc := NewService(st, nil)
	task := store.CronTask{ID: 23, Name: "private task"}
	run := store.CronRun{ID: 1, ExitCode: 7, Output: "private command output"}
	svc.NotifyCronFailure(ctx, task, run)
	svc.NotifyCronFailure(ctx, task, run)
	run.ID++
	svc.NotifyCronFailure(ctx, task, run)
	items, unread, err := st.ListNotifications(ctx, 10)
	if err != nil || len(items) != 2 || unread != 2 {
		t.Fatalf("want one notification per run, got %+v, unread=%d, err=%v", items, unread, err)
	}
	for _, n := range items {
		if n.Link != "/apps/cron" || !strings.Contains(n.Title, "#23") || strings.Contains(n.Title+n.Message, "private") {
			t.Fatalf("unexpected cron notification: %+v", n)
		}
	}
}
