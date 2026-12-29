package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/KOPElan/mingyue/internal/store"
)

var (
	errNoCatalog   = errors.New("no model catalog")
	errLogin       = errors.New("login required")
	errUnsupported = errors.New("unsupported method")
)

// A discovery child only gets a private empty cwd and no project, prompt,
// tools or permission grants. Codex/ACP use NDJSON, Copilot SDK uses LSP framing.
type catalogRPC struct {
	reader *bufio.Reader
	writer io.Writer
	framed bool
	seq    int
}

func (p *catalogRPC) send(data any) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if p.framed {
		if _, err := fmt.Fprintf(p.writer, "Content-Length: %d\r\n\r\n", len(raw)); err != nil {
			return err
		}
	} else {
		raw = append(raw, '\n')
	}
	_, err = p.writer.Write(raw)
	return err
}

func (p *catalogRPC) receive() (rpcEnvelope, error) {
	var msg rpcEnvelope
	var b []byte
	var err error
	if p.framed {
		hdr, e := textproto.NewReader(p.reader).ReadMIMEHeader()
		if e != nil {
			return msg, e
		}
		size, e := strconv.Atoi(hdr.Get("Content-Length"))
		if e != nil || size <= 0 || size > 4<<20 {
			return msg, errNoCatalog
		}
		b = make([]byte, size)
		_, err = io.ReadFull(p.reader, b)
	} else {
		b, err = p.reader.ReadBytes('\n')
	}
	if err != nil {
		return msg, err
	}
	err = json.Unmarshal(b, &msg)
	return msg, err
}

func (p *catalogRPC) call(method string, params any, dest any) error {
	p.seq++
	if err := p.send(map[string]any{"jsonrpc": "2.0", "id": p.seq, "method": method, "params": params}); err != nil {
		return err
	}
	for {
		msg, err := p.receive()
		if err != nil {
			return err
		}
		if msg.Method != "" {
			if len(msg.ID) > 0 {
				if err := p.send(map[string]any{"jsonrpc": "2.0", "id": msg.ID, "error": map[string]any{"code": -32601, "message": "unsupported"}}); err != nil {
					return err
				}
			}
			continue
		}
		if normalizeJSONID(msg.ID) != strconv.Itoa(p.seq) {
			continue
		}
		if e := msg.Error; e != nil {
			if e.Code == -32601 {
				return errUnsupported
			}
			reason := strings.ToLower(e.Message)
			if e.Code == -32000 || strings.Contains(reason, "authenticat") || strings.Contains(reason, "sign in") || strings.Contains(reason, "login") {
				return errLogin
			}
			return errNoCatalog
		}
		if dest == nil {
			return nil
		}
		return json.Unmarshal(msg.Result, dest)
	}
}

func probeCLI(ctx context.Context, bin, cli string, cfg store.AgentSettings) ([]AgentModel, error) {
	dir, err := os.MkdirTemp("", "mingyue-models-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	run := func(args []string, framed bool, read func(*catalogRPC) ([]AgentModel, error)) ([]AgentModel, error) {
		c, cancel := context.WithCancel(ctx)
		defer cancel()
		cmd := exec.CommandContext(c, bin, args...)
		cmd.Dir = dir
		cmd.Env = BuildProcessEnv(cfg)
		in, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		defer in.Close()
		out, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		defer out.Close()
		if err = cmd.Start(); err != nil {
			return nil, err
		}
		stop := context.AfterFunc(c, func() { _ = out.Close(); _ = in.Close() })
		defer func() { stop(); _ = in.Close(); cancel(); _ = cmd.Wait() }()
		return read(&catalogRPC{reader: bufio.NewReader(io.LimitReader(out, 8<<20)), writer: in, framed: framed})
	}
	if cli == "codex" {
		return run([]string{"app-server"}, false, listCodex)
	}
	if cli == "copilot" {
		models, err := run([]string{"--headless", "--no-auto-update", "--stdio"}, true, listCopilot)
		if len(models) > 0 || errors.Is(err, errLogin) || ctx.Err() != nil {
			return models, err
		}
	}
	args := []string{"acp"}
	if cli == "copilot" {
		args = []string{"--acp", "--stdio"}
	}
	return run(args, false, func(p *catalogRPC) ([]AgentModel, error) { return listACP(p, dir) })
}

func listCodex(p *catalogRPC) ([]AgentModel, error) {
	if err := p.call("initialize", map[string]any{"clientInfo": map[string]string{"name": "mingyue", "version": "1"}}, nil); err != nil {
		return nil, err
	}
	if err := p.send(map[string]string{"jsonrpc": "2.0", "method": "initialized"}); err != nil {
		return nil, err
	}
	var models []AgentModel
	params := map[string]any{"limit": 100, "includeHidden": false}
	for page := 0; page < 10; page++ {
		var result struct {
			Data []struct {
				ID, Model, DisplayName    string
				IsDefault, Hidden         bool
				SupportedReasoningEfforts []struct{ ReasoningEffort string }
			}
			NextCursor string
		}
		if err := p.call("model/list", params, &result); err != nil {
			return nil, err
		}
		for _, d := range result.Data {
			if d.Hidden {
				continue
			}
			model := AgentModel{ID: firstNonEmpty(d.Model, d.ID), Name: d.DisplayName, Default: d.IsDefault}
			for _, e := range d.SupportedReasoningEfforts {
				model.Efforts = append(model.Efforts, e.ReasoningEffort)
			}
			models = append(models, model)
		}
		if result.NextCursor == "" || params["cursor"] == result.NextCursor {
			break
		}
		params["cursor"] = result.NextCursor
	}
	return models, nil
}

func listCopilot(p *catalogRPC) ([]AgentModel, error) {
	if err := p.call("connect", struct{}{}, nil); err != nil && !errors.Is(err, errUnsupported) {
		return nil, err
	}
	var result struct {
		Models []struct {
			ID, Name                  string
			SupportedReasoningEfforts []string
			Policy                    *struct{ State string }
		}
	}
	if err := p.call("models.list", struct{}{}, &result); err != nil {
		return nil, err
	}
	var models []AgentModel
	for _, d := range result.Models {
		if d.Policy != nil && d.Policy.State == "disabled" {
			continue
		}
		models = append(models, AgentModel{ID: d.ID, Name: d.Name, Efforts: d.SupportedReasoningEfforts})
	}
	return models, nil
}

type acpChoice struct {
	Value   string      `json:"value"`
	Name    string      `json:"name"`
	Options []acpChoice `json:"options"`
}

func (o acpConfigOption) current() string {
	var value string
	_ = json.Unmarshal(o.CurrentValue, &value)
	return value
}

func (o acpConfigOption) choices() []acpChoice {
	var result []acpChoice
	for _, v := range o.Options {
		if len(v.Options) > 0 {
			result = append(result, v.Options...)
		} else if v.Value != "" {
			result = append(result, v)
		}
	}
	return result
}

func listACP(p *catalogRPC, dir string) ([]AgentModel, error) {
	var init struct {
		AgentCapabilities struct {
			SessionCapabilities struct{ Close json.RawMessage }
		}
	}
	if err := p.call("initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": struct{}{}}, &init); err != nil {
		return nil, err
	}
	var result struct {
		SessionID     string
		ConfigOptions []acpConfigOption
		Models        struct {
			CurrentModelID  string
			AvailableModels []struct{ ModelID, Name string }
		}
	}
	if err := p.call("session/new", map[string]any{"cwd": dir, "mcpServers": []any{}}, &result); err != nil {
		return nil, err
	}
	if len(init.AgentCapabilities.SessionCapabilities.Close) > 0 && result.SessionID != "" {
		_ = p.call("session/close", map[string]string{"sessionId": result.SessionID}, nil)
	}
	var models []AgentModel
	var efforts []string
	mid, eid := findACPConfigID(result.ConfigOptions, "model"), findACPConfigID(result.ConfigOptions, "thought_level")
	for _, opt := range result.ConfigOptions {
		if opt.ID == "" {
			continue
		}
		if opt.ID == mid {
			for _, v := range opt.choices() {
				models = append(models, AgentModel{ID: v.Value, Name: v.Name, Default: v.Value == opt.current()})
			}
		} else if opt.ID == eid {
			for _, v := range opt.choices() {
				efforts = append(efforts, v.Value)
			}
		}
	}
	if len(models) == 0 {
		for _, d := range result.Models.AvailableModels {
			models = append(models, AgentModel{ID: d.ModelID, Name: d.Name, Default: d.ModelID == result.Models.CurrentModelID})
		}
	}
	// ACP's effort picker describes the active model only.
	for i := range models {
		if models[i].Default {
			models[i].Efforts = efforts
		}
	}
	return models, nil
}
