package events

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHubSSEPublishAndUnsubscribe(t *testing.T) {
	hub := NewHub()
	srv := httptest.NewServer(hub)
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("SSE connect failed: %v", err)
	}
	defer resp.Body.Close()

	// Wait for subscriber registration.
	for i := 0; i < 20 && hub.SubscriberCount() == 0; i++ {
		time.Sleep(15 * time.Millisecond)
	}
	if hub.SubscriberCount() != 1 {
		t.Fatalf("expected 1 subscriber, got %d", hub.SubscriberCount())
	}

	go func() {
		time.Sleep(30 * time.Millisecond)
		hub.Publish("feature.updated", map[string]any{"id": "docker", "enabled": true})
	}()

	reader := bufio.NewReader(resp.Body)
	var lines []string
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read SSE stream: %v", err)
		}
		lines = append(lines, line)
		if strings.HasPrefix(line, "data: ") {
			break
		}
	}

	joined := strings.Join(lines, "")
	if !strings.Contains(joined, "event: feature.updated") || !strings.Contains(joined, `"docker"`) {
		t.Fatalf("unexpected SSE output: %s", joined)
	}

	cancel()
	for i := 0; i < 40 && hub.SubscriberCount() != 0; i++ {
		time.Sleep(15 * time.Millisecond)
	}
	if hub.SubscriberCount() != 0 {
		t.Fatalf("expected 0 subscribers after disconnect, got %d", hub.SubscriberCount())
	}
}
