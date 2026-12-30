package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/store"
)

func TestCLIJobRequiresFeatureAndConfirmation(t *testing.T) {
	app, _, db, _ := newMobileAuthTestServer(t)
	user, err := db.InitializeSetup(t.Context(), store.SetupParams{Username: "tester", DisplayName: "Tester", Password: "long-unit-test-pass", PortalTitle: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := db.CreateSession(t.Context(), user.ID, "test", "127.0.0.1", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	for _, confirm := range []string{"true", "false"} {
		want := http.StatusForbidden
		if confirm == "false" {
			if err := bootstrap.SetFeatureEnabled(app.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
				t.Fatal(err)
			}
			want = http.StatusBadRequest
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/agents/install", strings.NewReader(`{"cli_type":"codex","confirm":`+confirm+`}`))
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("blocked installer: got %d, want %d", w.Code, want)
		}
	}
	if items, err := db.ListBackgroundJobs(t.Context(), user.ID); err != nil || len(items) != 0 {
		t.Fatalf("blocked install started a job: %+v %v", items, err)
	}
}
