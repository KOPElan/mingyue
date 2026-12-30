package store

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestNotificationOnceConcurrentAndReopen(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "notifications.db")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	n := Notification{Source: "agents", Title: "Approval", Link: " /apps/agents?task=7 "}
	const key = "approval:7"
	const attempts = 12
	var results [attempts]*Notification
	var created [attempts]bool
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Go(func() {
			var err error
			results[i], created[i], err = st.CreateNotificationOnce(ctx, n, key)
			if err != nil {
				t.Errorf("publish %d: %v", i, err)
			}
		})
	}
	wg.Wait()
	if t.Failed() {
		return
	}
	first := *results[0]
	count := 0
	for i, rec := range results {
		if created[i] {
			count++
		}
		if *rec != first {
			t.Fatalf("inconsistent replay: %+v vs %+v", rec, first)
		}
	}
	if count != 1 || first.Link != "/apps/agents?task=7" {
		t.Fatalf("created %d times: %+v", count, first)
	}
	if err := st.MarkNotificationsRead(ctx, []int64{first.ID}, false); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	n.Title = "Changed"
	rec, inserted, err := reopened.CreateNotificationOnce(ctx, n, key)
	first.Read = true
	if err != nil || inserted || *rec != first {
		t.Fatalf("replay after restart: %+v, inserted=%t, err=%v", rec, inserted, err)
	}
	other := Notification{Source: "cron"}
	if _, inserted, err := reopened.CreateNotificationOnce(ctx, other, key); err != nil || !inserted {
		t.Fatalf("independent source: inserted=%t, err=%v", inserted, err)
	}
	if err := reopened.ClearNotifications(ctx, true); err != nil {
		t.Fatal(err)
	}
	rec, inserted, err = reopened.CreateNotificationOnce(ctx, n, key)
	if err != nil || !inserted || rec.ID == first.ID || rec.Read {
		t.Fatalf("cleared event was not reusable: %+v, inserted=%t, err=%v", rec, inserted, err)
	}
}

func TestNotificationReadAndRetention(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := t.Context()
	n := Notification{Source: "test"}
	if _, _, err := st.CreateNotificationOnce(ctx, n, "old"); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		if _, err := st.CreateNotification(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	if _, inserted, err := st.CreateNotificationOnce(ctx, n, "old"); err != nil || !inserted {
		t.Fatalf("evicted key: inserted=%t, err=%v", inserted, err)
	}
	assertUnread := func(want int) []Notification {
		t.Helper()
		items, unread, err := st.ListNotifications(ctx, 2)
		if err != nil || len(items) != 2 || unread != want {
			t.Fatalf("want 2 items and %d unread, got %d and %d, err=%v", want, len(items), unread, err)
		}
		return items
	}
	items := assertUnread(200)
	for _, ids := range [][]int64{nil, {}, {items[0].ID, -1}} {
		if err := st.MarkNotificationsRead(ctx, ids, false); err == nil {
			t.Fatalf("accepted invalid IDs %v", ids)
		}
		assertUnread(200)
	}
	if err := st.MarkNotificationsRead(ctx, []int64{items[0].ID, items[1].ID}, false); err != nil {
		t.Fatal(err)
	}
	items = assertUnread(198)
	if !items[0].Read || !items[1].Read {
		t.Fatalf("unexpected flags: %+v", items)
	}
	if err := st.MarkNotificationsRead(ctx, nil, true); err != nil {
		t.Fatal(err)
	}
	assertUnread(0)
}
