package agents

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/KOPElan/mingyue/internal/store"
)

type AgentModel struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Default bool     `json:"default,omitempty"`
	Efforts []string `json:"efforts,omitempty"`
}
type ModelCatalog struct {
	Models    []AgentModel `json:"models"`
	Source    string       `json:"source"`
	Issue     string       `json:"issue,omitempty"`
	FetchedAt int64        `json:"fetched_at,omitempty"`
}

//go:embed models.json
var builtInModels []byte

const referenceURL = "https://raw.githubusercontent.com/KOPElan/mingyue-store/main/agents/models.json"

type modelDiscovery struct {
	locks          sync.Map // per-engine gate, bounded by cliSpecs
	referenceMu    sync.Mutex
	referenceUntil time.Time
	reference      []byte
	transport      http.RoundTripper
}
type savedModels struct {
	Key       string
	Models    []AgentModel
	FetchedAt int64
}

// Cache only validated identifiers and labels. Never relay raw subprocess
// messages, catalog metadata, credentials or custom environment values.
func cleanModels(items []AgentModel, reference bool) []AgentModel {
	var result []AgentModel
	seen := make(map[string]bool)
	for _, v := range items {
		v.ID = strings.TrimSpace(v.ID)
		if v.ID == "" || len(v.ID) > 192 || seen[v.ID] || strings.IndexFunc(v.ID, unicode.IsControl) >= 0 {
			continue
		}
		if reference && (strings.HasPrefix(v.ID, "-") || strings.ContainsAny(v.ID, " \t/\\$;")) {
			continue
		}
		seen[v.ID] = true
		v.Name = strings.TrimSpace(v.Name)
		if v.Name == "" || len(v.Name) > 180 || strings.IndexFunc(v.Name, unicode.IsControl) >= 0 {
			v.Name = v.ID
		}
		if reference {
			v.Default = false
		}
		var efforts []string
		for _, effort := range v.Efforts {
			e := strings.ToLower(strings.TrimSpace(effort))
			if e != "" && store.ValidReasoningEffort(e) && !slices.Contains(efforts, e) {
				efforts = append(efforts, e)
			}
		}
		v.Efforts = efforts
		result = append(result, v)
		if len(result) == 256 {
			break
		}
	}
	return result
}

func decodeReference(data []byte, cli string) []AgentModel {
	var refs map[string][]AgentModel
	if json.Unmarshal(data, &refs) != nil {
		return nil
	}
	return cleanModels(refs[cli], true)
}

// A single public catalog, independent of the user's selected CLI or settings.
// Remote data is only advisory. It never selects a default or starts a CLI.
func (d *modelDiscovery) fallback(ctx context.Context, cli string) []AgentModel {
	d.referenceMu.Lock()
	defer d.referenceMu.Unlock()
	if time.Now().After(d.referenceUntil) {
		d.referenceUntil = time.Now().Add(5 * time.Minute)
		client := http.Client{Transport: d.transport, Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, referenceURL, nil)
		if resp, err := client.Do(req); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				if b, err := io.ReadAll(io.LimitReader(resp.Body, 65537)); err == nil && len(b) <= 65536 && len(decodeReference(b, cli)) > 0 {
					d.reference = b
					d.referenceUntil = time.Now().Add(6 * time.Hour)
				}
			}
		}
	}
	if models := decodeReference(d.reference, cli); len(models) > 0 {
		return models
	}
	return decodeReference(builtInModels, cli)
}

func (m *Manager) ModelCatalog(ctx context.Context, cli string, refresh bool) (ModelCatalog, error) {
	spec, ok := cliSpecs[cli]
	if !ok {
		return ModelCatalog{}, errNoCatalog
	}
	d := &m.discovery
	v, _ := d.locks.LoadOrStore(cli, make(chan struct{}, 1))
	gate := v.(chan struct{})
	select {
	case gate <- struct{}{}:
	default:
		// A concurrent refresh can reuse the result of the request in flight.
		refresh = false
		select {
		case gate <- struct{}{}:
		case <-ctx.Done():
			return ModelCatalog{}, ctx.Err()
		}
	}
	defer func() { <-gate }()
	cfg, err := m.store.GetAgentSettings(ctx)
	if err != nil {
		return ModelCatalog{}, err
	}
	raw, _ := json.Marshal([]any{cli, spec.override(cfg), cfg.ExtraPaths, cfg.CustomEnv})
	key := fmt.Sprintf("%x", sha256.Sum256(raw))
	storageKey := "agents.models." + cli
	var cache savedModels
	if s, ok, err := m.store.GetSetting(ctx, storageKey); err == nil && ok {
		if json.Unmarshal([]byte(s), &cache) != nil || cache.Key != key {
			cache = savedModels{}
		}
	}
	if !refresh && len(cache.Models) > 0 && time.Since(time.Unix(cache.FetchedAt, 0)) < 10*time.Minute {
		return ModelCatalog{Models: cache.Models, Source: "cache", FetchedAt: cache.FetchedAt}, nil
	}
	issue := "missing"
	if bin, found := ResolveBinary(spec.binary, spec.override(cfg), cfg); found {
		probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		models, err := probeCLI(probeCtx, bin, cli, cfg)
		cancel()
		models = cleanModels(models, false)
		if ctx.Err() != nil {
			return ModelCatalog{}, ctx.Err()
		}
		if err == nil && len(models) > 0 {
			now := time.Now().Unix()
			b, _ := json.Marshal(savedModels{Key: key, Models: models, FetchedAt: now})
			_ = m.store.SetSetting(ctx, storageKey, string(b))
			return ModelCatalog{Models: models, Source: "cli", FetchedAt: now}, nil
		}
		issue = "unavailable"
		if errors.Is(err, errLogin) {
			issue = "login"
		} else if errors.Is(probeCtx.Err(), context.DeadlineExceeded) {
			issue = "timeout"
		}
	}
	if len(cache.Models) > 0 {
		return ModelCatalog{Models: cache.Models, Source: "cache", Issue: issue, FetchedAt: cache.FetchedAt}, nil
	}
	return ModelCatalog{Models: d.fallback(ctx, cli), Source: "reference", Issue: issue}, nil
}
