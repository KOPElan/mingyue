package agents

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

// ACPConfig parameterizes a host CLI that speaks the Agent Client Protocol (ACP) over stdio JSON-RPC 2.0.
type ACPConfig struct {
	ID           string
	Name         string
	Description  string
	BinaryName   string
	Args         []string
	LoginCommand string
	ResolveBin   func(store.AgentSettings) string
}

// ACPAdapter drives any ACP-compatible CLI (such as Antigravity `agy acp` and GitHub Copilot `copilot --acp --stdio`).
type ACPAdapter struct {
	cfg ACPConfig
	// cmdFactory allows unit tests to inject a mock ACP stdio subprocess.
	cmdFactory func(ctx context.Context, binPath string, args []string, workDir string, env []string) *exec.Cmd
}

// NewACPAdapter constructs a reusable ACP adapter from config.
func NewACPAdapter(cfg ACPConfig) *ACPAdapter {
	return &ACPAdapter{cfg: cfg}
}

// NewAntigravityAdapter creates the Google Antigravity CLI (`agy acp`) adapter.
func NewAntigravityAdapter() *ACPAdapter {
	return NewACPAdapter(ACPConfig{
		ID:           "antigravity",
		Name:         "Antigravity CLI",
		Description:  "Google Antigravity CLI（通过原生 agy acp 开放协议双向接入）",
		BinaryName:   "agy",
		Args:         []string{"acp"},
		LoginCommand: "agy",
		ResolveBin:   func(c store.AgentSettings) string { return c.AntigravityBin },
	})
}

// NewCopilotAdapter creates the GitHub Copilot CLI (`copilot --acp --stdio`) adapter.
func NewCopilotAdapter() *ACPAdapter {
	return NewACPAdapter(ACPConfig{
		ID:           "copilot",
		Name:         "GitHub Copilot CLI",
		Description:  "GitHub Copilot CLI（通过原生 copilot --acp 开放协议双向接入）",
		BinaryName:   "copilot",
		Args:         []string{"--acp", "--stdio"},
		LoginCommand: "copilot",
		ResolveBin:   func(c store.AgentSettings) string { return c.CopilotBin },
	})
}

func (a *ACPAdapter) ID() string { return a.cfg.ID }

func (a *ACPAdapter) Info() AgentInfo {
	return AgentInfo{
		ID:           a.cfg.ID,
		Name:         a.cfg.Name,
		Description:  a.cfg.Description,
		Supported:    true,
		Planned:      false,
		LoginCommand: a.cfg.LoginCommand,
	}
}

func (a *ACPAdapter) binaryOverride(cfg store.AgentSettings) string {
	if a.cfg.ResolveBin == nil {
		return ""
	}
	return a.cfg.ResolveBin(cfg)
}

func (a *ACPAdapter) Detect(ctx context.Context, cfg store.AgentSettings) AgentInfo {
	info := a.Info()
	bin, ok := ResolveBinary(a.cfg.BinaryName, a.binaryOverride(cfg), cfg)
	if !ok {
		info.Installed = false
		info.Error = fmt.Sprintf("未检测到 %s 可执行文件，请在服务器安装或填写自定义路径", a.cfg.BinaryName)
		return info
	}
	info.Installed = true
	info.BinaryPath = bin

	vctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(vctx, bin, "--version")
	cmd.Env = BuildProcessEnv(cfg)
	out, err := cmd.CombinedOutput()
	if err != nil {
		info.Installed = false
		info.Error = fmt.Sprintf("检测到二进制但获取版本失败: %v", err)
		return info
	}
	info.Version = strings.TrimSpace(string(out))
	return info
}

type acpPermissionOption = ApprovalOption

type acpConfigOption struct {
	CurrentValue json.RawMessage `json:"currentValue"`
	Options      []acpChoice     `json:"options"`
	ID           string          `json:"id"`
	Category     string          `json:"category"`
}

// RunTurn spawns the ACP CLI subprocess, completes the `initialize` handshake, loads or creates a session,
// applies best-effort model/reasoning overrides, sends the prompt (with optional base64 images),
// streams unified events, and bridges interactive permission requests.
func (a *ACPAdapter) RunTurn(ctx context.Context, req TurnRequest, emit func(Event)) (*TurnResult, error) {
	bin, ok := ResolveBinary(a.cfg.BinaryName, a.binaryOverride(req.Settings), req.Settings)
	if !ok && a.cmdFactory == nil {
		return nil, fmt.Errorf("未找到 %s CLI，请先安装或在设置中配置 %s 路径", a.cfg.Name, a.cfg.BinaryName)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Give the peer a bounded window to process session/cancel. A separate
	// watchdog also breaks blocked pipe writes when a CLI stops reading.
	processCtx, kill := context.WithCancel(context.WithoutCancel(ctx))
	defer kill()
	turnCtx, endTurn := context.WithCancel(ctx)
	defer endTurn()
	var workers sync.WaitGroup
	env := BuildProcessEnv(req.Settings)
	var cmd *exec.Cmd
	if a.cmdFactory != nil {
		cmd = a.cmdFactory(processCtx, bin, a.cfg.Args, req.WorkDir, env)
	} else {
		cmd = exec.CommandContext(processCtx, bin, a.cfg.Args...)
		cmd.Dir = req.WorkDir
		cmd.Env = env
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stdin pipe: %w", a.cfg.ID, err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stdout pipe: %w", a.cfg.ID, err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("%s stderr pipe: %w", a.cfg.ID, err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 %s ACP 进程失败: %w", a.cfg.Name, err)
	}

	workers.Go(func() {
		select {
		case <-processCtx.Done():
			return
		case <-ctx.Done():
		}
		select {
		case <-processCtx.Done():
		case <-time.After(750 * time.Millisecond):
			kill()
		}
	})
	defer func() {
		endTurn()
		kill()
		_ = stdin.Close()
		_ = stdout.Close()
		_ = stderr.Close()
		workers.Wait()
		_ = cmd.Wait()
	}()

	var writeMu sync.Mutex
	sendJSON := func(payload any) error {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		raw = append(raw, '\n')
		writeMu.Lock()
		defer writeMu.Unlock()
		_, err = stdin.Write(raw)
		return err
	}

	var sessionID string
	var nextID atomic.Int64
	var pendingMu sync.Mutex
	pending := make(map[string]*pendingRPC)

	callRPC := func(callCtx context.Context, method string, params any) (json.RawMessage, error) {
		id := nextID.Add(1)
		idKey := fmt.Sprintf("%d", id)
		p := &pendingRPC{ch: make(chan rpcEnvelope, 1)}
		pendingMu.Lock()
		pending[idKey] = p
		pendingMu.Unlock()

		defer func() {
			pendingMu.Lock()
			delete(pending, idKey)
			pendingMu.Unlock()
		}()

		msg := map[string]any{
			"jsonrpc": "2.0",
			"id":      id,
			"method":  method,
			"params":  params,
		}
		if err := sendJSON(msg); err != nil {
			return nil, err
		}

		select {
		case <-callCtx.Done():
			if method == "session/prompt" {
				_ = sendJSON(map[string]any{"jsonrpc": "2.0", "method": "session/cancel", "params": map[string]any{"sessionId": sessionID}})
				// The original prompt response acknowledges cancellation. EOF and
				// watchdog expiry also unblock this wait.
				select {
				case <-p.ch:
				case <-processCtx.Done():
				}
			}
			return nil, callCtx.Err()
		case resp, ok := <-p.ch:
			if !ok {
				return nil, fmt.Errorf("%s ACP 连接已关闭", a.cfg.Name)
			}
			if resp.Error != nil {
				return nil, fmt.Errorf("%s ACP %s 失败 (%d): %s", a.cfg.ID, method, resp.Error.Code, resp.Error.Message)
			}
			return resp.Result, nil
		}
	}

	// Capture stderr lines as fallback logs.
	workers.Go(func() {
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 0, 16*1024), 512*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" {
				emit(Event{Type: EventTypeLog, Text: line})
			}
		}
	})

	var textMu sync.Mutex
	var textBuf strings.Builder
	var replayingHistory atomic.Bool
	var approvalSeq atomic.Int64

	handlePermissionRequest := func(rawID json.RawMessage, paramsRaw json.RawMessage) {
		var p map[string]any
		_ = json.Unmarshal(paramsRaw, &p)

		toolCall := extractMap(p, "toolCall")
		rawInput := extractMap(toolCall, "rawInput")
		title := extractString(toolCall, "title")
		if title == "" {
			title = extractString(p, "title")
		}
		rawKind := strings.ToLower(extractString(toolCall, "kind"))
		command := extractCommandString(rawInput)
		if command == "" {
			command = extractCommandString(toolCall)
		}
		cwd := extractString(rawInput, "cwd", "workingDirectory")
		diff := extractACPToolDiff(toolCall)

		kind := "other"
		switch {
		case strings.Contains(rawKind, "exec") || strings.Contains(rawKind, "command") || strings.Contains(rawKind, "bash") || command != "":
			kind = "command"
			if title == "" {
				title = "请求执行终端命令"
			}
		case strings.Contains(rawKind, "edit") || strings.Contains(rawKind, "write") || strings.Contains(rawKind, "file") || diff != "":
			kind = "file_change"
			if title == "" {
				title = "请求修改文件"
			}
		default:
			if title == "" {
				title = "请求执行操作"
			}
		}

		var options []acpPermissionOption
		if rawOpts, ok := p["options"]; ok {
			if b, err := json.Marshal(rawOpts); err == nil {
				_ = json.Unmarshal(b, &options)
			}
		}

		options = validACPOptions(options)
		decisions := []string{"cancel"}
		for _, opt := range options {
			decisions = append(decisions, "acp:"+opt.OptionID)
		}
		approvalID := fmt.Sprintf("appr-%d-%d", req.EntryID, approvalSeq.Add(1))
		apprReq := ApprovalRequest{
			ApprovalID: approvalID,
			TaskID:     req.TaskID,
			EntryID:    req.EntryID,
			Kind:       kind,
			Title:      title,
			Command:    command,
			Cwd:        cwd,
			Diff:       diff,
			Decisions:  decisions,
			Options:    options,
		}

		decision := "cancel"
		if len(options) > 0 && req.ApprovalMode == store.AgentApprovalModeUnattended {
			for _, opt := range options {
				if opt.Kind == "allow_once" {
					decision = "acp:" + opt.OptionID
					break
				}
			}
			emit(Event{
				Type:     EventTypeApprovalResolved,
				Title:    title,
				Command:  command,
				Decision: decision,
				Approval: &apprReq,
			})
		} else if len(options) > 0 && req.WaitApproval != nil {
			d, err := req.WaitApproval(turnCtx, apprReq)
			if err != nil {
				decision = "cancel"
			} else if strings.TrimSpace(d) != "" {
				decision = strings.TrimSpace(d)
			}
		}

		if turnCtx.Err() != nil {
			decision = "cancel"
		}
		outcome := mapACPDecisionToOutcome(decision, options)
		_ = sendJSON(map[string]any{
			"jsonrpc": "2.0",
			"id":      json.RawMessage(rawID),
			"result": map[string]any{
				"outcome": outcome,
			},
		})
	}

	handleSessionUpdate := func(paramsRaw json.RawMessage) {
		// Suppress history replay emitted during `session/load` so old turns are never duplicated.
		if replayingHistory.Load() {
			return
		}
		var p map[string]any
		if err := json.Unmarshal(paramsRaw, &p); err != nil {
			return
		}
		update := extractMap(p, "update")
		if update == nil {
			update = p
		}
		updateKind := extractString(update, "sessionUpdate", "type")
		switch updateKind {
		case "agent_message_chunk":
			if txt := extractACPContentText(update); txt != "" {
				textMu.Lock()
				textBuf.WriteString(txt)
				textMu.Unlock()
				emit(Event{
					Type: EventTypeTextDelta,
					Text: txt,
				})
			}
		case "agent_thought_chunk":
			if txt := extractACPContentText(update); txt != "" {
				emit(Event{
					Type: EventTypeReasoningDelta,
					Text: txt,
				})
			}
		case "tool_call":
			itemID := extractString(update, "toolCallId", "id")
			toolKind := extractString(update, "kind")
			title := extractString(update, "title")
			rawInput := extractMap(update, "rawInput")
			command := extractCommandString(rawInput)
			if title == "" {
				title = describeACPItem(toolKind, command)
			}
			status := strings.ToLower(extractString(update, "status"))
			if status == "" {
				status = "running"
			}
			emit(Event{
				Type:     EventTypeItemStarted,
				ItemID:   itemID,
				ItemKind: toolKind,
				Title:    title,
				Command:  command,
				Cwd:      extractString(rawInput, "cwd", "workingDirectory"),
				Status:   status,
			})
		case "tool_call_update":
			itemID := extractString(update, "toolCallId", "id")
			toolKind := extractString(update, "kind")
			title := extractString(update, "title")
			rawInput := extractMap(update, "rawInput")
			command := extractCommandString(rawInput)
			status := strings.ToLower(extractString(update, "status"))
			outText := extractACPUpdateText(update)
			switch status {
			case "completed", "failed":
				if title == "" {
					title = describeACPItem(toolKind, command)
				}
				emit(Event{
					Type:     EventTypeItemCompleted,
					ItemID:   itemID,
					ItemKind: toolKind,
					Title:    title,
					Command:  command,
					Text:     outText,
					Status:   status,
				})
			default:
				if outText != "" {
					emit(Event{
						Type:   EventTypeItemDelta,
						ItemID: itemID,
						Text:   outText,
					})
				} else {
					if title == "" {
						title = describeACPItem(toolKind, command)
					}
					if status == "" {
						status = "running"
					}
					emit(Event{
						Type:     EventTypeItemStarted,
						ItemID:   itemID,
						ItemKind: toolKind,
						Title:    title,
						Command:  command,
						Status:   status,
					})
				}
			}
		}
	}

	// Reader loop for stdout JSON-RPC frames.
	workers.Go(func() {
		defer func() {
			pendingMu.Lock()
			for _, p := range pending {
				close(p.ch)
			}
			pending = map[string]*pendingRPC{}
			pendingMu.Unlock()
		}()

		reader := bufio.NewReaderSize(stdout, 64*1024)
		for {
			line, err := reader.ReadBytes('\n')
			if len(line) > 0 {
				trimmed := strings.TrimSpace(string(line))
				if trimmed != "" {
					var env rpcEnvelope
					if jerr := json.Unmarshal([]byte(trimmed), &env); jerr != nil {
						emit(Event{Type: EventTypeLog, Text: trimmed})
					} else if env.Method == "" && len(env.ID) > 0 {
						key := normalizeJSONID(env.ID)
						pendingMu.Lock()
						if p, ok := pending[key]; ok {
							p.ch <- env
							delete(pending, key)
						}
						pendingMu.Unlock()
					} else if env.Method != "" && len(env.ID) > 0 {
						if env.Method == "session/request_permission" {
							workers.Go(func() { handlePermissionRequest(env.ID, env.Params) })
						} else {
							_ = sendJSON(map[string]any{
								"jsonrpc": "2.0",
								"id":      json.RawMessage(env.ID),
								"error": map[string]any{
									"code":    -32601,
									"message": "method not supported by client: " + env.Method,
								},
							})
						}
					} else if env.Method == "session/update" {
						handleSessionUpdate(env.Params)
					}
				}
			}
			if err != nil {
				return
			}
		}
	})

	// 1. Initialize handshake
	initCtx, initCancel := context.WithTimeout(ctx, 20*time.Second)
	initRes, err := callRPC(initCtx, "initialize", map[string]any{
		"protocolVersion":    1,
		"clientCapabilities": map[string]any{},
		"clientInfo": map[string]any{
			"name":    "mingyue",
			"version": config.Version,
		},
	})
	initCancel()
	if err != nil {
		return nil, fmt.Errorf("%s initialize 失败: %w", a.cfg.Name, err)
	}

	canLoadSession, supportsImage := parseACPCapabilities(initRes)

	// 2. Load existing session (suppressing replayed history) or create a new session.
	var configOpts []acpConfigOption

	if strings.TrimSpace(req.ExternalSessionID) != "" && canLoadSession {
		loadCtx, loadCancel := context.WithTimeout(ctx, 25*time.Second)
		replayingHistory.Store(true)
		loadRes, lerr := callRPC(loadCtx, "session/load", map[string]any{
			"sessionId":  strings.TrimSpace(req.ExternalSessionID),
			"cwd":        req.WorkDir,
			"mcpServers": []any{},
		})
		replayingHistory.Store(false)
		loadCancel()
		if lerr == nil {
			sessionID = strings.TrimSpace(req.ExternalSessionID)
			configOpts = extractACPConfigOptions(loadRes)
		} else {
			emit(Event{Type: EventTypeLog, Text: fmt.Sprintf("session/load 失败，将创建新会话: %v", lerr)})
		}
	}

	if sessionID == "" {
		if req.ExternalSessionID != "" {
			if req.FreshContext == nil {
				return nil, errors.New("会话恢复失败，缺少原始任务上下文")
			}
			req.Prompt, req.Attachments = req.FreshContext()
		}
		newCtx, newCancel := context.WithTimeout(ctx, 25*time.Second)
		newRes, nerr := callRPC(newCtx, "session/new", map[string]any{
			"cwd":        req.WorkDir,
			"mcpServers": []any{},
		})
		newCancel()
		if nerr != nil {
			return nil, fmt.Errorf("%s session/new 失败: %w", a.cfg.Name, nerr)
		}
		var newMap map[string]any
		_ = json.Unmarshal(newRes, &newMap)
		sessionID = extractString(newMap, "sessionId", "id")
		if sessionID == "" {
			return nil, fmt.Errorf("%s session/new 未返回 sessionId", a.cfg.Name)
		}
		configOpts = extractACPConfigOptions(newRes)
	}

	// 3. Keep compatible clients running, but tell the user if a requested
	// model or effort was not acknowledged. A model change can replace the
	// entire set of ACP options, including the effort control and its ID.
	sel := RunSelection{Requested: strings.TrimSpace(req.Model), Effort: strings.TrimSpace(req.ReasoningEffort)}
	set := func(key, value string) (string, bool) {
		cfgID := findACPConfigID(configOpts, key)
		method := "session/set_config_option"
		params := map[string]any{"sessionId": sessionID}
		if cfgID != "" {
			params["configId"] = cfgID
			if key == "thought_level" {
				for _, opt := range configOpts {
					if opt.ID != cfgID {
						continue
					}
					for _, v := range opt.choices() {
						if strings.EqualFold(v.Value, value) {
							value = v.Value
							break
						}
					}
				}
			}
			params["value"] = value
		} else if key == "model" {
			method = "session/set_model"
			params["modelId"] = value
		} else {
			return "", false
		}
		optCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		reply, err := callRPC(optCtx, method, params)
		if err != nil {
			emit(Event{Type: EventTypeLog, Text: fmt.Sprintf("设置 %s=%s 未生效: %v", key, value, err)})
			return "", false
		}
		if opts := extractACPConfigOptions(reply); len(opts) > 0 {
			configOpts = opts
			current := currentACPValue(opts, key)
			return current, current == "" || strings.EqualFold(current, value)
		}
		return "", true
	}
	if sel.Requested != "" {
		reported, ok := set("model", sel.Requested)
		sel.Reported = reported
		switch {
		case !ok:
			sel.Status = "rejected"
		case reported != "":
			sel.Status = "confirmed"
		default:
			sel.Status = "accepted"
		}
	} else {
		sel.Reported = currentACPValue(configOpts, "model")
	}
	if sel.Effort != "" {
		_, ok := set("thought_level", sel.Effort)
		sel.EffortRejected = !ok
	}
	if sel.Requested != "" || sel.Reported != "" || sel.Effort != "" {
		emit(Event{Type: EventTypeSelection, Selection: &sel})
	}

	// 4. Build prompt content blocks (text + optional base64 images if supported).
	blocks := make([]map[string]any, 0, 1+len(req.Attachments))
	blocks = append(blocks, map[string]any{
		"type": "text",
		"text": req.Prompt,
	})
	if supportsImage {
		const maxInlineImageBytes = 10 * 1024 * 1024
		for _, att := range req.Attachments {
			if !att.IsImage || strings.TrimSpace(att.StoragePath) == "" {
				continue
			}
			info, serr := os.Stat(att.StoragePath)
			if serr != nil || info.IsDir() || info.Size() > maxInlineImageBytes {
				continue
			}
			data, rerr := os.ReadFile(att.StoragePath)
			if rerr != nil {
				continue
			}
			mimeType := strings.TrimSpace(att.MimeType)
			if mimeType == "" {
				mimeType = "image/png"
			}
			blocks = append(blocks, map[string]any{
				"type":     "image",
				"mimeType": mimeType,
				"data":     base64.StdEncoding.EncodeToString(data),
			})
		}
	}

	// 5. Execute the prompt and wait for completion or cancellation.
	promptRes, perr := callRPC(ctx, "session/prompt", map[string]any{
		"sessionId": sessionID,
		"prompt":    blocks,
	})

	textMu.Lock()
	finalText := strings.TrimSpace(textBuf.String())
	textMu.Unlock()

	if perr != nil {
		if errors.Is(ctx.Err(), context.Canceled) || errors.Is(perr, context.Canceled) {
			return &TurnResult{
				ExternalSessionID: sessionID,
				FinalText:         finalText,
				Status:            store.AgentRunStatusCancelled,
				ErrorMessage:      "已由用户中止",
			}, nil
		}
		return &TurnResult{
			ExternalSessionID: sessionID,
			FinalText:         finalText,
			Status:            store.AgentRunStatusFailed,
			ErrorMessage:      perr.Error(),
		}, perr
	}

	var reply struct {
		StopReason string `json:"stopReason"`
	}
	result := &TurnResult{ExternalSessionID: sessionID, FinalText: finalText, Status: store.AgentRunStatusFailed}
	if err := json.Unmarshal(promptRes, &reply); err != nil || reply.StopReason == "" {
		result.ErrorMessage = "ACP 未返回有效的 stopReason"
		return result, nil
	}
	switch reply.StopReason {
	case "end_turn":
		result.Status = store.AgentRunStatusCompleted
	case "cancelled", "canceled":
		result.Status = store.AgentRunStatusCancelled
		result.ErrorMessage = "已中止执行"
	case "refusal":
		result.ErrorMessage = "模型拒绝执行该请求"
	case "max_tokens", "max_turn_requests":
		result.ErrorMessage = "已达到模型限制，任务未完成：" + reply.StopReason
	default:
		result.ErrorMessage = "未知的 ACP stopReason：" + reply.StopReason
	}
	return result, nil
}

func parseACPCapabilities(raw json.RawMessage) (canLoadSession bool, supportsImage bool) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return false, false
	}
	caps := extractMap(m, "agentCapabilities")
	if caps == nil {
		caps = extractMap(m, "capabilities")
	}
	if caps == nil {
		return false, false
	}
	if v, ok := caps["loadSession"].(bool); ok {
		canLoadSession = v
	}
	if pc := extractMap(caps, "promptCapabilities"); pc != nil {
		if v, ok := pc["image"].(bool); ok {
			supportsImage = v
		}
	}
	return canLoadSession, supportsImage
}

func extractACPConfigOptions(raw json.RawMessage) []acpConfigOption {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	rawOpts, ok := m["configOptions"]
	if !ok || rawOpts == nil {
		return nil
	}
	b, err := json.Marshal(rawOpts)
	if err != nil {
		return nil
	}
	var out []acpConfigOption
	_ = json.Unmarshal(b, &out)
	return out
}

func currentACPValue(opts []acpConfigOption, key string) string {
	id := findACPConfigID(opts, key)
	for _, v := range opts {
		if id != "" && v.ID == id {
			return v.current()
		}
	}
	return ""
}

func findACPConfigID(opts []acpConfigOption, target string) string {
	target = strings.ToLower(strings.TrimSpace(target))
	for _, opt := range opts {
		cat := strings.ToLower(strings.TrimSpace(opt.Category))
		id := strings.ToLower(strings.TrimSpace(opt.ID))
		if cat == target || id == target {
			return opt.ID
		}
	}
	if target == "thought_level" {
		for _, opt := range opts {
			id := strings.ToLower(strings.TrimSpace(opt.ID))
			if strings.Contains(id, "thought") || strings.Contains(id, "reasoning") || strings.Contains(id, "effort") {
				return opt.ID
			}
		}
	}
	return ""
}

func validACPOptions(options []ApprovalOption) []ApprovalOption {
	counts := make(map[string]int)
	for _, opt := range options {
		counts[opt.OptionID]++
	}
	var out []ApprovalOption
	for _, opt := range options {
		if counts[opt.OptionID] != 1 || strings.TrimSpace(opt.Name) == "" || strings.TrimSpace(opt.OptionID) == "" || strings.TrimSpace(opt.OptionID) != opt.OptionID {
			continue
		}
		switch opt.Kind {
		case "allow_once", "allow_always", "reject_once", "reject_always":
			out = append(out, opt)
		}
	}
	return out
}

func mapACPDecisionToOutcome(decision string, options []ApprovalOption) map[string]any {
	// Legacy clients can only express one-shot choices. A remembered ACP
	// decision has agent-defined scope, so it requires an explicit option ID.
	for _, opt := range validACPOptions(options) {
		if decision == "acp:"+opt.OptionID || (decision == "accept" && opt.Kind == "allow_once") || (decision == "decline" && opt.Kind == "reject_once") {
			return map[string]any{"outcome": "selected", "optionId": opt.OptionID}
		}
	}
	return map[string]any{"outcome": "cancelled"}
}

func extractACPContentText(update map[string]any) string {
	if c := extractMap(update, "content"); c != nil {
		if t := extractString(c, "text"); t != "" {
			return t
		}
	}
	return extractString(update, "text", "delta")
}

func extractACPToolDiff(toolCall map[string]any) string {
	if toolCall == nil {
		return ""
	}
	if s := extractString(toolCall, "diff"); s != "" {
		return s
	}
	rawContent, ok := toolCall["content"].([]any)
	if !ok {
		return ""
	}
	var sb strings.Builder
	for _, entry := range rawContent {
		em, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		if strings.EqualFold(extractString(em, "type"), "diff") {
			path := extractString(em, "path")
			oldText := extractString(em, "oldText")
			newText := extractString(em, "newText")
			if path != "" {
				sb.WriteString("--- " + path + "\n+++ " + path + "\n")
			}
			if oldText != "" {
				sb.WriteString("- " + oldText + "\n")
			}
			if newText != "" {
				sb.WriteString("+ " + newText + "\n")
			}
		}
	}
	return strings.TrimSpace(sb.String())
}

func extractACPUpdateText(update map[string]any) string {
	if rawContent, ok := update["content"].([]any); ok {
		var sb strings.Builder
		for _, entry := range rawContent {
			em, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			if inner := extractMap(em, "content"); inner != nil {
				if t := extractString(inner, "text"); t != "" {
					sb.WriteString(t)
				}
			} else if t := extractString(em, "text"); t != "" {
				sb.WriteString(t)
			}
		}
		return sb.String()
	}
	return extractACPContentText(update)
}

func describeACPItem(toolKind string, command string) string {
	lower := strings.ToLower(strings.TrimSpace(toolKind))
	switch {
	case strings.Contains(lower, "exec") || strings.Contains(lower, "command") || command != "":
		if command != "" {
			return "执行命令: " + command
		}
		return "执行终端命令"
	case strings.Contains(lower, "edit") || strings.Contains(lower, "write"):
		return "修改工作区文件"
	case strings.Contains(lower, "read"):
		return "读取文件"
	case strings.Contains(lower, "search") || strings.Contains(lower, "fetch"):
		return "检索信息"
	case toolKind != "":
		return toolKind
	default:
		return "执行步骤"
	}
}
