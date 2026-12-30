package jobs

import (
	"context"
	"errors"
	"testing"
)

func TestBackgroundJobBoundedWrites(t *testing.T) {
	for _, tc := range []struct {
		terminal bool
		failures int
		want     int
	}{
		{false, 1, 1}, {true, 0, 1}, {true, 1, 2}, {true, 3, 2},
	} {
		calls := 0
		err := writeResult(tc.terminal, func(ctx context.Context) error {
			if ctx.Err() != nil {
				t.Fatal("reused canceled context")
			}
			calls++
			if calls <= tc.failures {
				return errors.New("database busy")
			}
			return nil
		})
		if calls != tc.want || (err != nil) != (tc.failures >= calls) {
			t.Fatalf("case %+v: got %d calls, error %v", tc, calls, err)
		}
	}
}
