package helper

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDockerComposeValidationAndSave(t *testing.T) {
	if _, err := ValidateComposeName("../escape"); err == nil {
		t.Errorf("expected path traversal compose name to fail")
	}
	if _, err := ValidateComposeName("-bad"); err == nil {
		t.Errorf("expected leading dash compose name to fail")
	}
	if got, err := ValidateComposeName("My-App_1"); err != nil || got != "my-app_1" {
		t.Fatalf("ValidateComposeName got (%q, %v)", got, err)
	}

	root := t.TempDir()
	raw, _ := json.Marshal(DockerComposeDeployParams{
		Name:        "demo-web",
		Content:     "services:\n  web:\n    image: nginx:alpine\n",
		ComposeRoot: root,
		Deploy:      false,
	})
	if _, err := handleDockerComposeDeploy(context.Background(), raw); err != nil {
		t.Fatalf("handleDockerComposeDeploy save-only: %v", err)
	}

	getRaw, _ := json.Marshal(DockerComposeGetParams{Name: "demo-web", ComposeRoot: root})
	gotAny, err := handleDockerComposeGet(context.Background(), getRaw)
	if err != nil {
		t.Fatalf("handleDockerComposeGet: %v", err)
	}
	gotStack := gotAny.(DockerComposeStack)
	if !gotStack.Managed || !strings.Contains(gotStack.Content, "nginx:alpine") {
		t.Fatalf("unexpected stack: %+v", gotStack)
	}
}

func TestRunDockerComposeV2(t *testing.T) {
	origResolver := dockerComposeResolver
	origRunner := dockerComposeRunner
	t.Cleanup(func() {
		dockerComposeResolver = origResolver
		dockerComposeRunner = origRunner
	})

	var calls [][]string
	dockerComposeResolver = func(context.Context) (dockerComposeCmd, error) {
		return dockerComposeCmd{bin: "docker", prefix: []string{"compose"}, isV2: true}, nil
	}
	dockerComposeRunner = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{bin}, args...))
		return []byte("ok"), nil
	}

	out, err := runDockerCompose(context.Background(), "-p", "npm", "-f", "/tmp/compose.yml", "up", "-d", "--pull", "always")
	if err != nil {
		t.Fatalf("runDockerCompose v2 unexpected error: %v", err)
	}
	if string(out) != "ok" {
		t.Fatalf("unexpected output: %q", string(out))
	}
	want := [][]string{
		{"docker", "compose", "-p", "npm", "-f", "/tmp/compose.yml", "up", "-d", "--pull", "always"},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
}

func TestRunDockerComposeV1FallbackHandlesPullAlways(t *testing.T) {
	origResolver := dockerComposeResolver
	origRunner := dockerComposeRunner
	t.Cleanup(func() {
		dockerComposeResolver = origResolver
		dockerComposeRunner = origRunner
	})

	var calls [][]string
	dockerComposeResolver = func(context.Context) (dockerComposeCmd, error) {
		return dockerComposeCmd{bin: "/usr/local/bin/docker-compose", isV2: false}, nil
	}
	dockerComposeRunner = func(_ context.Context, bin string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{bin}, args...))
		return []byte("ok"), nil
	}

	if _, err := runDockerCompose(context.Background(), "-p", "npm", "-f", "/tmp/compose.yml", "up", "-d", "--remove-orphans", "--pull", "always"); err != nil {
		t.Fatalf("runDockerCompose v1 unexpected error: %v", err)
	}
	want := [][]string{
		{"/usr/local/bin/docker-compose", "-p", "npm", "-f", "/tmp/compose.yml", "pull"},
		{"/usr/local/bin/docker-compose", "-p", "npm", "-f", "/tmp/compose.yml", "up", "-d", "--remove-orphans"},
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
}

func TestDockerComposeDeploySurfacesResolverError(t *testing.T) {
	origResolver := dockerComposeResolver
	t.Cleanup(func() {
		dockerComposeResolver = origResolver
	})

	missingMsg := "宿主机未安装 Docker Compose 插件（docker compose / docker-compose）。请在服务器安装：Ubuntu/Debian 可执行 sudo apt install -y docker-compose-plugin 或 sudo apt install -y docker-compose-v2"
	dockerComposeResolver = func(context.Context) (dockerComposeCmd, error) {
		return dockerComposeCmd{}, errors.New(missingMsg)
	}

	raw, _ := json.Marshal(DockerComposeDeployParams{
		Name:        "nginx-proxy-manager",
		Content:     "services:\n  app:\n    image: jc21/nginx-proxy-manager:latest\n",
		ComposeRoot: t.TempDir(),
		Deploy:      true,
	})
	_, err := handleDockerComposeDeploy(context.Background(), raw)
	if err == nil {
		t.Fatalf("expected missing compose error")
	}
	if !strings.Contains(err.Error(), missingMsg) {
		t.Fatalf("expected error to contain %q, got %q", missingMsg, err.Error())
	}
	if strings.Contains(err.Error(), "docker --help") {
		t.Fatalf("unexpected docker --help output in error: %q", err.Error())
	}
}

func TestHandleDockerComposePrepareDirs(t *testing.T) {
	root := t.TempDir()
	stackDir := filepath.Join(root, "npm")
	dataDir := filepath.Join(stackDir, "data")
	extraDir := filepath.Join(t.TempDir(), "nested", "letsencrypt")

	raw, _ := json.Marshal(DockerComposePrepareDirsParams{
		Name:        "npm",
		ComposeRoot: root,
		Paths:       []string{dataDir, extraDir},
	})
	resAny, err := handleDockerComposePrepareDirs(context.Background(), raw)
	if err != nil {
		t.Fatalf("prepare dirs failed: %v", err)
	}
	res := resAny.(DockerComposePrepareDirsResult)
	if !res.StackDirCreated {
		t.Fatalf("expected StackDirCreated=true, got false")
	}
	if _, err := os.Stat(dataDir); err != nil {
		t.Fatalf("expected dataDir to exist: %v", err)
	}
	if _, err := os.Stat(extraDir); err != nil {
		t.Fatalf("expected extraDir to exist: %v", err)
	}
	if len(res.CreatedDirs) < 2 {
		t.Fatalf("expected created dirs to be tracked, got %v", res.CreatedDirs)
	}

	// Reject reserved system paths and relative paths.
	for _, bad := range []string{"/etc/evil", "./relative", filepath.Join(root, "config.yml")} {
		badRaw, _ := json.Marshal(DockerComposePrepareDirsParams{
			Name:        "npm",
			ComposeRoot: root,
			Paths:       []string{bad},
		})
		if _, err := handleDockerComposePrepareDirs(context.Background(), badRaw); err == nil {
			t.Fatalf("expected error for invalid path %q", bad)
		}
	}
}

func TestDockerComposeDeployRollbackOnFailure(t *testing.T) {
	origResolver := dockerComposeResolver
	origRunner := dockerComposeRunner
	t.Cleanup(func() {
		dockerComposeResolver = origResolver
		dockerComposeRunner = origRunner
	})

	dockerComposeResolver = func(context.Context) (dockerComposeCmd, error) {
		return dockerComposeCmd{bin: "docker", prefix: []string{"compose"}, isV2: true}, nil
	}
	dockerComposeRunner = func(_ context.Context, _ string, args ...string) ([]byte, error) {
		for _, a := range args {
			if a == "up" {
				return []byte("bind source path does not exist"), errors.New("exit status 1")
			}
		}
		return []byte("down ok"), nil
	}

	// 1) Fresh stack fails -> stackDir & compose.yml are rolled back.
	root1 := t.TempDir()
	stack1 := filepath.Join(root1, "fresh-app")
	raw1, _ := json.Marshal(DockerComposeDeployParams{
		Name:        "fresh-app",
		Content:     "services:\n  app:\n    image: alpine\n",
		ComposeRoot: root1,
		Deploy:      true,
	})
	if _, err := handleDockerComposeDeploy(context.Background(), raw1); err == nil {
		t.Fatalf("expected deploy error")
	}
	if _, err := os.Stat(stack1); !os.IsNotExist(err) {
		t.Fatalf("expected fresh stackDir %s to be deleted on rollback, stat err=%v", stack1, err)
	}

	// 2) Fresh stack after prepare_dirs + RollbackOnFailure -> stackDir & empty extra created dirs removed.
	root2 := t.TempDir()
	stack2 := filepath.Join(root2, "prepared-app")
	extraBase := t.TempDir()
	extraNested := filepath.Join(extraBase, "sub", "letsencrypt")
	prepRaw, _ := json.Marshal(DockerComposePrepareDirsParams{
		Name:        "prepared-app",
		ComposeRoot: root2,
		Paths:       []string{filepath.Join(stack2, "data"), extraNested},
	})
	prepAny, err := handleDockerComposePrepareDirs(context.Background(), prepRaw)
	if err != nil {
		t.Fatalf("prepare dirs failed: %v", err)
	}
	prepRes := prepAny.(DockerComposePrepareDirsResult)

	if prepRes.PreparationID == "" {
		t.Fatal("expected helper preparation ID")
	}
	wrong, _ := json.Marshal(DockerComposeDeployParams{Name: "wrong", ComposeRoot: root2, Content: "services: {}", PreparationID: prepRes.PreparationID})
	if _, err := handleDockerComposeDeploy(context.Background(), wrong); err == nil {
		t.Fatal("preparation must be bound to stack")
	}
	raw2, _ := json.Marshal(DockerComposeDeployParams{
		Name:              "prepared-app",
		PreparationID:     prepRes.PreparationID,
		Content:           "services:\n  app:\n    image: alpine\n",
		ComposeRoot:       root2,
		Deploy:            true,
		RollbackOnFailure: prepRes.StackDirCreated,
		CreatedDirs:       prepRes.CreatedDirs,
	})
	if _, err := handleDockerComposeDeploy(context.Background(), raw2); err == nil {
		t.Fatalf("expected deploy error")
	}
	if _, err := os.Stat(stack2); !os.IsNotExist(err) {
		t.Fatalf("expected prepared stackDir %s to be removed on rollback", stack2)
	}
	if _, err := os.Stat(filepath.Join(extraBase, "sub")); !os.IsNotExist(err) {
		t.Fatalf("expected empty created dir tree to be removed on rollback")
	}

	if _, err := handleDockerComposeDeploy(context.Background(), raw2); err == nil || !strings.Contains(err.Error(), "记录失效") {
		t.Fatal("preparation reused")
	}
	// 3) A stale rollback flag and caller-supplied paths cannot delete existing data.
	root3 := t.TempDir()
	stack3 := filepath.Join(root3, "existing-app")
	sentinel := filepath.Join(stack3, "keep.txt")
	if err := os.MkdirAll(stack3, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	extra := t.TempDir()
	config := filepath.Join(stack3, "compose.yml")
	if err := os.WriteFile(config, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	raw3, _ := json.Marshal(DockerComposeDeployParams{
		Name:              "existing-app",
		Content:           "services:\n  app:\n    image: alpine\n",
		ComposeRoot:       root3,
		Deploy:            true,
		RollbackOnFailure: true,
		CreatedDirs:       []string{sentinel, extra, stack3},
	})
	if _, err := handleDockerComposeDeploy(context.Background(), raw3); err == nil {
		t.Fatalf("expected deploy error")
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("expected pre-existing data file to be preserved: %v", err)
	}

	if _, err := os.Stat(extra); err != nil {
		t.Fatal("removed unrelated empty directory")
	}
	if data, err := os.ReadFile(config); err != nil || string(data) != "original" {
		t.Fatalf("lost existing config: %s %v", data, err)
	}
	// 4) A blocked config write must not recursively remove a pre-existing stack.
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(config, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := handleDockerComposeDeploy(context.Background(), raw3); err == nil {
		t.Fatal("expected config write failure")
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatal("lost data after config write failure")
	}
}

func TestComposeCleanupPreservesReplacedAndPopulatedDirectories(t *testing.T) {
	root := t.TempDir()
	created := make(composeDirectories)
	replaced := filepath.Join(root, "replaced")
	populated := filepath.Join(root, "populated")
	for _, path := range []string{replaced, populated} {
		if err := created.mkdir(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Rename(replaced, replaced+".original"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(replaced, 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(populated, "keep")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	created.cleanup()
	for _, path := range []string{replaced, marker} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}

func TestComposeRemovalBoundaries(t *testing.T) {
	oldResolver, oldRunner := dockerComposeResolver, dockerComposeRunner
	t.Cleanup(func() { dockerComposeResolver, dockerComposeRunner = oldResolver, oldRunner })
	dockerComposeResolver = func(context.Context) (dockerComposeCmd, error) {
		return dockerComposeCmd{bin: "docker", prefix: []string{"compose"}, isV2: true}, nil
	}

	for _, tc := range []string{"stop", "down", "delete", "failure", "timeout", "cancelled", "missing", "moved", "replaced", "modified"} {
		t.Run(tc, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "app")
			config := filepath.Join(dir, "compose.yml")
			data := filepath.Join(dir, "data")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			write := func(path string, content string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if tc != "missing" {
				write(config, "services: {}")
			}
			write(data, "keep me")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			dockerComposeRunner = func(_ context.Context, bin string, args ...string) ([]byte, error) {
				calls++
				action := "down"
				if tc == "stop" {
					action = "stop"
				}
				if bin != "docker" || !reflect.DeepEqual(args, []string{"compose", "-p", "app", "-f", config, action}) {
					t.Fatalf("unexpected command %s %v", bin, args)
				}
				switch tc {
				case "failure":
					return []byte("cannot stop service"), errors.New("exit status 1")
				case "timeout":
					return nil, context.DeadlineExceeded
				case "cancelled":
					cancel()
				case "replaced":
					if err := os.Rename(dir, dir+".old"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(dir, 0700); err != nil {
						t.Fatal(err)
					}
					write(config, "services: {}")
					write(data, "keep me")
				case "modified":
					write(config, "services: {new: {}}")
				}
				return nil, nil
			}

			var err error
			if tc == "stop" || tc == "down" {
				raw, _ := json.Marshal(DockerComposeActionParams{Name: "app", ComposeRoot: root, Action: tc})
				_, err = handleDockerComposeAction(ctx, raw)
			} else {
				p := DockerComposeDeleteParams{Name: "app", ComposeRoot: root, ExpectedDir: dir}
				if tc == "moved" {
					p.ExpectedDir = dir + ".old"
				}
				raw, _ := json.Marshal(p)
				_, err = handleDockerComposeDelete(ctx, raw)
			}
			success := tc == "stop" || tc == "down" || tc == "delete"
			if success != (err == nil) {
				t.Fatalf("success=%t, err=%v", success, err)
			}
			wantCalls := 1
			if tc == "missing" || tc == "moved" {
				wantCalls = 0
			}
			if calls != wantCalls {
				t.Fatalf("got %d invocations, want %d", calls, wantCalls)
			}
			if tc == "delete" {
				if _, err := os.Stat(dir); !os.IsNotExist(err) {
					t.Fatalf("expected removed directory, got %v", err)
				}
			} else if content, err := os.ReadFile(data); err != nil || string(content) != "keep me" {
				t.Fatalf("lost data: %q, err=%v", content, err)
			}
		})
	}
}
