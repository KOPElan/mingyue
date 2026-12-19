package helper

import (
	"context"
	"encoding/json"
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
