package helper

import (
	"context"
	"encoding/json"
	"errors"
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
