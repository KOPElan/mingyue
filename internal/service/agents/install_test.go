package agents

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeHTTP func(*http.Request) (*http.Response, error)

func (f fakeHTTP) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func testResponse(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestCLIInstallerRejectsUnsafeScript(t *testing.T) {
	spec := cliSpecs["codex"]
	for _, mode := range []string{"redirect", "error", "html", "oversized", "valid"} {
		t.Run(mode, func(t *testing.T) {
			installer := cliInstaller{transport: fakeHTTP(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() == spec.url {
					r := testResponse(302, "")
					dest := spec.redirect
					if mode == "redirect" {
						dest = "https://example.org/unsafe"
					}
					r.Header.Set("Location", dest)
					return r, nil
				}
				if req.URL.String() != spec.redirect {
					t.Fatalf("followed untrusted redirect: %s", req.URL)
				}
				switch mode {
				case "error":
					return testResponse(503, "#!/bin/sh"), nil
				case "html":
					return testResponse(200, "<html>oops</html>"), nil
				case "oversized":
					return testResponse(200, "#!/bin/sh\n"+strings.Repeat(" ", 512<<10)), nil
				}
				return testResponse(200, "#!/bin/sh\necho ok\n"), nil
			})}
			_, err := installer.download(context.Background(), spec)
			if (err == nil) != (mode == "valid") {
				t.Fatalf("download: %v", err)
			}
		})
	}
}

func expectInstallStages(t *testing.T, stages <-chan string, want ...string) {
	t.Helper()
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for _, expected := range want {
		select {
		case got := <-stages:
			if got != expected {
				t.Fatalf("expected stage %q, got %q", expected, got)
			}
		case <-timeout.C:
			t.Fatalf("timed out waiting for stage %q", expected)
		}
	}
	select {
	case got := <-stages:
		t.Fatalf("unexpected stage %q", got)
	default:
	}
}

func TestCLIInstallerLifecycle(t *testing.T) {
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		t.Skip("unprivileged Linux only")
	}
	m, _, _ := serialSetup(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("SHELL", "/bin/false")
	t.Setenv("PREFIX", "/do-not-use")
	t.Setenv("MINGYUE_TEST_SECRET", "not-for-installers")
	ctx := context.Background()
	if _, err := m.StartCLIInstall(ctx, "unknown"); err == nil {
		t.Fatal("unknown CLI accepted")
	}
	paused := make(chan struct{})
	m.installer.transport = fakeHTTP(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != cliSpecs["antigravity"].url {
			t.Errorf("wrong URL %s", r.URL)
		}
		select {
		case <-paused:
		case <-r.Context().Done():
			return nil, r.Context().Err()
		}
		return testResponse(200, `#!/bin/bash
set -eu
test -z "${MINGYUE_TEST_SECRET:-}"
test -z "${PREFIX:-}"
mkdir -p "$HOME/.local/bin"
printf '#!/bin/sh\necho agy-test\n' > "$HOME/.local/bin/agy"
chmod +x "$HOME/.local/bin/agy"
`), nil
	})
	stages := make(chan string, 8)
	status, err := m.StartCLIInstallWithProgress(ctx, "antigravity", func(stage string) { stages <- stage })
	if err != nil || status.Stage != "downloading" {
		t.Fatalf("start %+v %v", status, err)
	}
	expectInstallStages(t, stages, "downloading")
	if _, err := m.StartCLIInstallWithProgress(ctx, "antigravity", func(string) { stages <- "duplicate" }); err == nil {
		t.Fatal("duplicate accepted")
	}
	expectInstallStages(t, stages) // A rejected duplicate must never report progress.
	close(paused)
	expectInstallStages(t, stages, "installing", "verifying", "success")
	status = m.InstallStatus()
	if status.Stage != "success" || status.Version != "agy-test" {
		t.Fatalf("install %+v", status)
	}
	if _, err := os.Stat(filepath.Join(home, ".local/bin/agy")); err != nil {
		t.Fatal(err)
	}
	var login string
	for _, info := range m.DetectAgents(ctx) {
		if info.ID == "antigravity" {
			login = info.LoginCommand
		}
	}
	if login != "~/.local/bin/agy" {
		t.Errorf("login command with unmodified PATH: %q", login)
	}
	if result, _ := m.StartCLIInstall(ctx, "antigravity"); result.Reason != "exists" {
		t.Errorf("overwrite: %+v", result)
	}
}

func TestCLIInstallerRevokedDuringProgress(t *testing.T) {
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		t.Skip("unprivileged Linux only")
	}
	m, _, _ := serialSetup(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", "/usr/bin:/bin")
	t.Setenv("SHELL", "/bin/false")
	var enabled atomic.Bool
	enabled.Store(true)
	m.SetDispatchGuard(enabled.Load)
	m.installer.transport = fakeHTTP(func(*http.Request) (*http.Response, error) {
		return testResponse(200, `#!/bin/bash
echo ran > "$HOME/script-ran"
`), nil
	})

	stages := make(chan string, 8)
	resume := make(chan struct{})
	ctx := t.Context()
	status, err := m.StartCLIInstallWithProgress(ctx, "antigravity", func(stage string) {
		stages <- stage
		if stage == "installing" {
			// Simulate a synchronous progress write waiting for the database.
			select {
			case <-resume:
			case <-ctx.Done():
			}
		}
	})
	if err != nil || status.Stage != "downloading" {
		t.Fatalf("start %+v %v", status, err)
	}
	expectInstallStages(t, stages, "downloading", "installing")
	enabled.Store(false)
	close(resume)
	expectInstallStages(t, stages, "failed")
	if status := m.InstallStatus(); status.Reason != "disabled" {
		t.Fatalf("expected disabled installer, got %+v", status)
	}
	if _, err := os.Stat(filepath.Join(home, "script-ran")); !os.IsNotExist(err) {
		t.Fatalf("installer ran after module revocation: %v", err)
	}
}
