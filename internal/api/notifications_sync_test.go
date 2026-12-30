package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

// Check events in order so duplicate or stale events fail the test.
func nextSyncEvent(t *testing.T, stream *bufio.Scanner, want string) string {
	t.Helper()
	var event string
	for stream.Scan() {
		line := stream.Text()
		if name, ok := strings.CutPrefix(line, "event: "); ok {
			event = name
		}
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			if event != want {
				t.Fatalf("expected %s, received %s: %s", want, event, data)
			}
			return data
		}
	}
	t.Fatalf("SSE ended waiting for %s: %v", want, stream.Err())
	return ""
}

func TestNotificationSync(t *testing.T) {
	_, ts, st, _ := newMobileAuthTestServer(t)
	desktop := setupAdminCookie(t, ts.URL)
	user, err := st.ValidateSession(t.Context(), desktop.Value)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := st.CreateSession(t.Context(), user.ID, "mobile", "127.0.0.1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	mobile := &http.Cookie{Name: sessionCookieName, Value: token}

	webhooks := make(chan string, 2)
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		select {
		case webhooks <- string(body):
		default:
			t.Error("unexpected extra webhook")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer webhook.Close()
	if _, err := st.SaveAlertSettings(t.Context(), store.AlertSettings{Enabled: true, WebhookURL: webhook.URL}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	request := func(cookie *http.Cookie, method, path, contentType, body string, status int) io.Reader {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, ts.URL+"/api/v1"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if path == "/events" && res.StatusCode == http.StatusOK {
			t.Cleanup(func() { res.Body.Close() })
			if status != http.StatusOK {
				t.Fatal("anonymous SSE request succeeded")
			}
			return res.Body
		}
		defer res.Body.Close()
		msg, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, res.StatusCode, msg)
		}
		return bytes.NewReader(msg)
	}

	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/events", ""},
		{"GET", "/notifications", ""},
		{"POST", "/notifications/read", `{"all":true}`},
		{"DELETE", "/notifications", ""},
	} {
		request(nil, tc.method, tc.path, "application/json", tc.body, http.StatusUnauthorized)
	}

	streams := []*bufio.Scanner{
		bufio.NewScanner(request(desktop, "GET", "/events", "", "", http.StatusOK)),
		bufio.NewScanner(request(mobile, "GET", "/events", "", "", http.StatusOK)),
	}
	checkList := func(unread int, items ...store.Notification) {
		t.Helper()
		var list NotificationsListOutput
		body := request(mobile, "GET", "/notifications", "", "", http.StatusOK)
		if err := json.NewDecoder(body).Decode(&list.Body); err != nil {
			t.Fatal(err)
		}
		if list.Body.UnreadCount != unread || !slices.Equal(list.Body.Items, items) {
			t.Fatalf("expected unread=%d items=%+v, got %+v", unread, items, list.Body)
		}
	}
	checkCreated := func(messageID int64) store.Notification {
		t.Helper()
		link := fmt.Sprintf("/apps/anydrop?topic=1&message=%d", messageID)
		var first store.Notification
		for i, stream := range streams {
			signal := nextSyncEvent(t, stream, "anydrop.created")
			var ids map[string]int64
			if err := json.Unmarshal([]byte(signal), &ids); err != nil || len(ids) != 2 || ids["id"] != messageID || ids["topic_id"] != 1 {
				t.Fatalf("expected only message and topic IDs, got %s", signal)
			}
			data := nextSyncEvent(t, stream, "notification.created")
			var n store.Notification
			if err := json.Unmarshal([]byte(data), &n); err != nil {
				t.Fatal(err)
			}
			if n.Source != "anydrop" || n.Link != link || n.ID <= 0 || n.Read || n.Title == "" || n.Message == "" || strings.Contains(data, "private-") {
				t.Fatalf("unexpected notification for %s: %s", link, data)
			}
			if i == 0 {
				first = n
			} else if n != first {
				t.Fatalf("different notifications on two devices: %+v vs %+v", first, n)
			}
		}
		select {
		case payload := <-webhooks:
			if !json.Valid([]byte(payload)) || strings.Contains(payload, "private-") {
				t.Fatalf("unexpected webhook: %s", payload)
			}
		case <-ctx.Done():
			t.Fatal("missing Anydrop webhook")
		}
		return first
	}
	change := func(method, path, body string) {
		t.Helper()
		request(desktop, method, path, "application/json", body, http.StatusOK)
		for _, stream := range streams {
			if data := nextSyncEvent(t, stream, "notification.changed"); data != "{}" {
				t.Fatalf("expected invalidation only, got %s", data)
			}
		}
	}

	var message store.AnydropMessage
	text := request(desktop, "POST", "/anydrop/messages", "application/json", `{"topic_id":1,"content":"private-clipboard"}`, http.StatusOK)
	if err := json.NewDecoder(text).Decode(&message); err != nil {
		t.Fatal(err)
	}
	first := checkCreated(message.ID)
	checkList(1, first)
	request(desktop, "POST", "/notifications/read", "application/json", `{"ids":[]}`, http.StatusBadRequest)
	checkList(1, first)

	var upload strings.Builder
	writer := multipart.NewWriter(&upload)
	part, err := writer.CreateFormFile("file", "private-filename.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, "private-file-content"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	var files AnydropListOutput
	file := request(mobile, "POST", "/anydrop/upload?topic_id=1&caption=private-caption", writer.FormDataContentType(), upload.String(), http.StatusOK)
	if err := json.NewDecoder(file).Decode(&files.Body); err != nil || len(files.Body.Messages) != 1 {
		t.Fatalf("unexpected upload response: %+v, %v", files.Body, err)
	}
	second := checkCreated(files.Body.Messages[0].ID)
	checkList(2, second, first)

	change("POST", "/notifications/read", fmt.Sprintf(`{"ids":[%d]}`, first.ID))
	first.Read = true
	checkList(1, second, first)
	change("DELETE", "/notifications?read_only=true", "")
	checkList(1, second)
	change("POST", "/notifications/read", `{"all":true}`)
	second.Read = true
	checkList(0, second)
	change("DELETE", "/notifications", "")
	checkList(0)
}
