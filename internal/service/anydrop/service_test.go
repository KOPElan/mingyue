package anydrop

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/store"
)

func TestAnydropTopicsMessagesUploadAndDelete(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	st, err := store.Open(filepath.Join(tmp, "mingyue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	fm := files.NewManager(tmp)
	svc := NewService(st, fm, filepath.Join(tmp, "Anydrop"), events.NewHub())

	// Default topic exists automatically.
	topics, err := st.ListAnydropTopics(ctx)
	if err != nil || len(topics) != 1 || !topics[0].IsDefault {
		t.Fatalf("expected 1 default topic, got %+v err=%v", topics, err)
	}

	// Create a new topic ("工作").
	workTopic, err := st.CreateAnydropTopic(ctx, store.AnydropTopicInput{
		Name:        "工作",
		Description: "工作资料与截图",
		Icon:        "briefcase",
		Accent:      "violet",
	})
	if err != nil {
		t.Fatalf("CreateAnydropTopic failed: %v", err)
	}

	// Text message in default topic (1)
	m1, err := svc.SendText(ctx, 1, "记住明天备份 NAS 照片", "Mozilla/5.0 (iPhone)")
	if err != nil || m1.Kind != "text" || m1.DeviceLabel != "iPhone" || m1.TopicID != 1 {
		t.Fatalf("SendText failed: %+v err=%v", m1, err)
	}

	// Private/local URL in work topic
	m2, err := svc.SendText(ctx, workTopic.ID, "http://192.168.100.200:7070/apps/anydrop", "Mozilla/5.0 (Windows NT 10.0)")
	if err != nil || m2.Kind != "link" || m2.TopicID != workTopic.ID {
		t.Fatalf("SendText link failed: %+v err=%v", m2, err)
	}

	// Streamed image upload in work topic
	m3, err := svc.UploadStream(ctx, workTopic.ID, "vacation.png", "海边风景", "Mozilla/5.0 (Macintosh)", bytes.NewBufferString("png-binary-content"))
	if err != nil || m3.Kind != "image" || m3.FileName != "vacation.png" || m3.TopicID != workTopic.ID {
		t.Fatalf("UploadStream failed: %+v err=%v", m3, err)
	}
	if _, err := os.Stat(m3.FilePath); err != nil {
		t.Fatalf("uploaded attachment missing on disk: %v", err)
	}

	// Topic-scoped filter & search
	imgs, err := st.ListAnydropMessages(ctx, workTopic.ID, "image", "vacation", false, 20)
	if err != nil || len(imgs) != 1 {
		t.Fatalf("expected 1 filtered image in work topic, got %d err=%v", len(imgs), err)
	}
	defaultMsgs, err := st.ListAnydropMessages(ctx, 1, "all", "", false, 20)
	if err != nil || len(defaultMsgs) != 1 {
		t.Fatalf("expected 1 message in default topic, got %d err=%v", len(defaultMsgs), err)
	}

	// Batch delete inside work topic
	deleted := svc.BatchDelete(ctx, []int64{m2.ID, m3.ID}, true)
	if deleted != 2 {
		t.Fatalf("expected 2 batch deleted, got %d", deleted)
	}
	if _, err := os.Stat(m3.FilePath); !os.IsNotExist(err) {
		t.Fatalf("expected backing file removed on batch delete")
	}

	// Deleting default topic must fail; deleting custom topic succeeds.
	if err := svc.DeleteTopic(ctx, 1, true); err == nil {
		t.Fatalf("expected default topic deletion to be rejected")
	}
	if err := svc.DeleteTopic(ctx, workTopic.ID, true); err != nil {
		t.Fatalf("DeleteTopic work failed: %v", err)
	}
}
