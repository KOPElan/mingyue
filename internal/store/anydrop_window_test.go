package store

import (
	"context"
	"testing"
)

func TestAnydropMessageWindow(t *testing.T) {
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	var ids []int64
	for i := 0; i < 302; i++ {
		msg, err := s.CreateAnydropMessage(ctx, CreateAnydropInput{TopicID: 1, Kind: "text", Content: "message"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, msg.ID)
	}
	for _, tc := range []struct {
		through, first, last int64
		size                 int
	}{{0, ids[2], ids[301], 300}, {ids[300], ids[1], ids[300], 300}, {ids[0], ids[0], ids[0], 1}} {
		rows, err := s.ListAnydropMessagesFiltered(ctx, AnydropQueryOptions{TopicID: 1, ThroughID: tc.through, Limit: 300})
		if err != nil || len(rows) != tc.size || rows[0].ID != tc.first || rows[len(rows)-1].ID != tc.last {
			t.Fatalf("window %+v: %d rows, %v", tc, len(rows), err)
		}
	}
}
