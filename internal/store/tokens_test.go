package store

import (
	"context"
	"strings"
	"testing"
)

func TestAPITokenLifecycle(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	u, err := st.InitializeSetup(ctx, SetupParams{
		Username: "admin",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("InitializeSetup: %v", err)
	}

	created, err := st.CreateAPIToken(ctx, u.ID, "iPhone Shortcut", "anydrop", 30)
	if err != nil {
		t.Fatalf("CreateAPIToken: %v", err)
	}
	if !strings.HasPrefix(created.RawToken, "my_pat_") {
		t.Fatalf("unexpected raw token format: %q", created.RawToken)
	}

	gotUser, scope, err := st.ValidateAPIToken(ctx, created.RawToken)
	if err != nil || gotUser == nil || gotUser.ID != u.ID || scope != "anydrop" {
		t.Fatalf("ValidateAPIToken got user=%v scope=%q err=%v", gotUser, scope, err)
	}

	tokens, err := st.ListAPITokens(ctx, u.ID)
	if err != nil || len(tokens) != 1 || tokens[0].LastUsedAt == "" {
		t.Fatalf("ListAPITokens len=%d err=%v", len(tokens), err)
	}

	if err := st.DeleteAPIToken(ctx, u.ID, created.Token.ID); err != nil {
		t.Fatalf("DeleteAPIToken: %v", err)
	}
	if _, _, err := st.ValidateAPIToken(ctx, created.RawToken); err == nil {
		t.Fatalf("expected revoked token to fail validation")
	}
}
