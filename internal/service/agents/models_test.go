package agents

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestAgentModelProtocols(t *testing.T) {
	var writes bytes.Buffer
	pipe := func(framed bool, replies ...string) *catalogRPC {
		t.Helper()
		writes.Reset()
		var r bytes.Buffer
		for _, s := range replies {
			if framed {
				fmt.Fprintf(&r, "Content-Length: %d\r\n\r\n%s", len(s), s)
			} else {
				fmt.Fprintln(&r, s)
			}
		}
		return &catalogRPC{reader: bufio.NewReader(&r), writer: &writes, framed: framed}
	}
	codex, err := listCodex(pipe(false, `{"id":1,"result":{}}`, `{"method":"note"}`,
		`{"id":2,"result":{"data":[{"id":"alias","model":"test","displayName":"Test","isDefault":true,"supportedReasoningEfforts":[{"reasoningEffort":"low"},{"reasoningEffort":"max"}]},{"model":"secret","hidden":true}],"nextCursor":"second"}}`,
		`{"id":3,"result":{"data":[{"id":"other"}]}}`))
	if err != nil || len(codex) != 2 || codex[0].ID != "test" || !codex[0].Default || len(codex[0].Efforts) != 2 || !strings.Contains(writes.String(), `"cursor":"second"`) || strings.Contains(writes.String(), "thread/start") {
		t.Fatalf("codex %+v %v", codex, err)
	}
	cop, err := listCopilot(pipe(true, `{"id":1,"result":{"protocolVersion":4}}`, `{"method":"account.authChanged"}`, `{"id":2,"result":{"models":[{"id":"allowed","name":"A","supportedReasoningEfforts":["medium"]},{"id":"hidden","policy":{"state":"disabled"}}]}}`))
	if err != nil || len(cop) != 1 || cop[0].ID != "allowed" || len(cop[0].Efforts) != 1 || !strings.Contains(writes.String(), "Content-Length:") {
		t.Fatalf("copilot %+v %v", cop, err)
	}
	acp, err := listACP(pipe(false, `{"id":1,"result":{"agentCapabilities":{"sessionCapabilities":{"close":{}}}}}`,
		`{"id":2,"result":{"sessionId":"temporary","configOptions":[{"id":"model","currentValue":"b","options":[{"group":"p","options":[{"value":"a","name":"A"},{"value":"b","name":"B"}]}]},{"id":"thought_level","options":[{"value":"high"}]}]}}`, `{"id":3,"result":{}}`), "/tmp")
	if err != nil || len(acp) != 2 || !acp[1].Default || len(acp[0].Efforts) > 0 || len(acp[1].Efforts) != 1 || strings.Contains(writes.String(), "session/prompt") || !strings.Contains(writes.String(), "session/close") {
		t.Fatalf("ACP %+v %v", acp, err)
	}
	legacy, err := listACP(pipe(false, `{"id":1,"result":{}}`, `{"id":2,"result":{"models":{"currentModelId":"g","availableModels":[{"modelId":"g","name":"G"}]}}}`), "/tmp")
	if err != nil || len(legacy) != 1 || !legacy[0].Default {
		t.Fatalf("legacy %+v %v", legacy, err)
	}
	_, err = listACP(pipe(false, `{"id":1,"result":{}}`, `{"id":2,"error":{"code":-32000,"message":"Authentication required"}}`), "/tmp")
	if !errors.Is(err, errLogin) {
		t.Fatal(err)
	}
}

func TestAgentModelDiscoveryCache(t *testing.T) {
	ctx := context.Background()
	m, _, _ := serialSetup(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "codex")
	script := `#!/bin/sh
read -r line
echo '{"id":1,"result":{}}'
read -r line
read -r line
echo '{"id":2,"result":{"data":[{"model":"ok","displayName":"Model One","isDefault":true},{"id":"ok"}]}}'
`
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := store.AgentSettings{CodexBin: bin}
	if _, err := m.store.SaveAgentSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	get := func(refresh bool, source, id string) {
		t.Helper()
		result, err := m.ModelCatalog(ctx, "codex", refresh)
		if err != nil || result.Source != source || len(result.Models) == 0 || result.Models[0].ID != id {
			t.Fatalf("wanted %s %s got %+v %v", source, id, result, err)
		}
	}
	get(false, "cli", "ok")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	get(false, "cache", "ok")
	fallback, err := m.ModelCatalog(ctx, "codex", true)
	if err != nil || fallback.Source != "cache" || fallback.Issue == "" || len(fallback.Models) != 1 {
		t.Fatalf("%+v %v", fallback, err)
	}
	cfg.CustomEnv = map[string]string{"CLI_ENV_TEST": "other-account"}
	if _, err := m.store.SaveAgentSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	m.discovery.transport = fakeHTTP(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != referenceURL || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "" {
			t.Fatal("unexpected request")
		}
		return testResponse(200, `{"codex":[{"id":"ref","name":"Reference","default":true},{"id":"-invalid"}]}`), nil
	})
	get(true, "reference", "ref")
	m.discovery.reference = nil
	m.discovery.referenceUntil = time.Time{}
	m.discovery.transport = fakeHTTP(func(r *http.Request) (*http.Response, error) { return testResponse(503, "unavailable"), nil })
	get(true, "reference", "gpt-5.5")
	if _, err := m.ModelCatalog(ctx, "invalid", false); err == nil {
		t.Fatal("unknown CLI allowed")
	}
	for cli := range cliSpecs {
		if len(decodeReference(builtInModels, cli)) == 0 {
			t.Fatalf("no reference for %s", cli)
		}
	}
}

func TestAgentModelProbeTimeout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wait")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexec sleep 60\n"), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := probeCLI(ctx, path, "codex", store.AgentSettings{}); err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("timeout: %v", err)
	}
}
