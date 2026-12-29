package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

// CodexAdapter drives the host `codex` CLI via its native `codex app-server` JSON-RPC 2.0 stdio protocol.
type CodexAdapter struct {
	// cmdFactory allows unit tests to inject a mock `codex app-server` subprocess.
	cmdFactory func(ctx context.Context, binPath string, workDir string, env []string) *exec.Cmd
}

// NewCodexAdapter creates a Codex CLI adapter.
func NewCodexAdapter() *CodexAdapter {
	return &CodexAdapter{}
}

func (a *CodexAdapter) ID() string { return "codex" }

func (a *CodexAdapter) Info() AgentInfo {
	return AgentInfo{
		ID:           "codex",
		Name:         "Codex CLI",
		Description:  "OpenAI Codex CLI（通过原生 codex app-server JSON-RPC 双向协议接入）",
		Supported:    true,
		Planned:      false,
		LoginCommand: "codex login",
	}
}

func (a *CodexAdapter) Detect(ctx context.Context, cfg store.AgentSettings) AgentInfo {
	info := a.Info()
	bin, ok := ResolveBinary("codex", cfg.CodexBin, cfg)
	if !ok {
		info.Installed = false
		info.Error = "未检测到 codex 可执行文件，请在服务器安装或填写自定义路径"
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

type rpcEnvelope struct {
	JSONRPC string          `json:"jsonrpc,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcErrorObj    `json:"error,omitempty"`
}

type rpcErrorObj struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type pendingRPC struct {
	ch chan rpcEnvelope
}

// RunTurn spawns `codex app-server`, initializes the JSON-RPC handshake, starts or resumes a thread,
// executes one turn, streams unified events, and bridges interactive approval prompts.
func (a *CodexAdapter) RunTurn(ctx context.Context, req TurnRequest, emit func(Event)) (*TurnResult, error) {
	bin, ok := ResolveBinary("codex", req.Settings.CodexBin, req.Settings)
	if !ok && a.cmdFactory == nil {
		return nil, errors.New("未找到 codex CLI，请先安装或在设置中配置 codex 路径")
	}

	env := BuildProcessEnv(req.Settings)
	var cmd *exec.Cmd
	if a.cmdFactory != nil {
		cmd = a.cmdFactory(ctx, bin, req.WorkDir, env)
	} else {
		cmd = exec.CommandContext(ctx, bin, "app-server")
		cmd.Dir = req.WorkDir
		cmd.Env = env
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("codex stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("codex stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("codex stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动 codex app-server 失败: %w", err)
	}

	defer func() {
		_ = stdin.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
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
			return nil, callCtx.Err()
		case resp, ok := <-p.ch:
			if !ok {
				return nil, errors.New("codex app-server 连接已关闭")
			}
			if resp.Error != nil {
				return nil, fmt.Errorf("codex RPC %s 失败 (%d): %s", method, resp.Error.Code, resp.Error.Message)
			}
			return resp.Result, nil
		}
	}

	// Capture stderr lines as fallback logs.
	go func() {
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 0, 16*1024), 512*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" {
				emit(Event{Type: EventTypeLog, Text: line})
			}
		}
	}()

	type turnDoneInfo struct {
		status string
		errMsg string
	}
	turnDoneCh := make(chan turnDoneInfo, 1)
	readErrCh := make(chan error, 1)

	var textMu sync.Mutex
	var textBuf strings.Builder
	var finalMessage string

	var threadID string
	var turnID string
	var approvalSeq atomic.Int64

	handleApproval := func(rawID json.RawMessage, method string, paramsRaw json.RawMessage) {
		var p map[string]any
		_ = json.Unmarshal(paramsRaw, &p)

		kind := "other"
		title := "请求执行操作"
		command := extractCommandString(p)
		cwd := extractString(p, "cwd", "workingDirectory")
		diff := extractString(p, "diff", "patch", "changesSummary")
		decisions := extractStringSlice(p, "availableDecisions")
		if len(decisions) == 0 {
			decisions = []string{"accept", "acceptForSession", "decline"}
		}

		lowerMethod := strings.ToLower(method)
		if strings.Contains(lowerMethod, "command") || command != "" {
			kind = "command"
			title = "请求执行终端命令"
		} else if strings.Contains(lowerMethod, "file") || strings.Contains(lowerMethod, "patch") {
			kind = "file_change"
			title = "请求修改文件"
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
		}

		decision := "accept"
		if req.ApprovalMode == store.AgentApprovalModeUnattended {
			emit(Event{
				Type:     EventTypeApprovalResolved,
				Title:    title,
				Command:  command,
				Decision: decision,
				Approval: &apprReq,
			})
		} else if req.WaitApproval != nil {
			d, err := req.WaitApproval(ctx, apprReq)
			if err != nil {
				decision = "cancel"
			} else if strings.TrimSpace(d) != "" {
				decision = strings.TrimSpace(d)
			}
		}

		_ = sendJSON(map[string]any{
			"jsonrpc": "2.0",
			"id":      json.RawMessage(rawID),
			"result": map[string]any{
				"decision": decision,
			},
		})
	}

	// Reader loop for stdout JSON-RPC frames.
	go func() {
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
						// Response to our RPC request
						key := normalizeJSONID(env.ID)
						pendingMu.Lock()
						if p, ok := pending[key]; ok {
							p.ch <- env
						}
						pendingMu.Unlock()
					} else if env.Method != "" && len(env.ID) > 0 {
						// Server-initiated RPC request (e.g. approval prompt)
						lowerM := strings.ToLower(env.Method)
						if strings.Contains(lowerM, "approval") {
							go handleApproval(env.ID, env.Method, env.Params)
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
					} else if env.Method != "" {
						// Server notification
						var p map[string]any
						_ = json.Unmarshal(env.Params, &p)
						switch env.Method {
						case "item/agentMessage/delta":
							delta := extractString(p, "delta", "text")
							if delta != "" {
								textMu.Lock()
								textBuf.WriteString(delta)
								textMu.Unlock()
								emit(Event{
									Type:   EventTypeTextDelta,
									ItemID: extractString(p, "itemId"),
									Text:   delta,
								})
							}
						case "item/reasoning/summaryTextDelta", "item/reasoning/textDelta":
							delta := extractString(p, "delta", "text")
							if delta != "" {
								emit(Event{
									Type:   EventTypeReasoningDelta,
									ItemID: extractString(p, "itemId"),
									Text:   delta,
								})
							}
						case "item/commandExecution/outputDelta", "item/fileChange/outputDelta":
							delta := extractString(p, "delta", "text", "output")
							if delta != "" {
								emit(Event{
									Type:   EventTypeItemDelta,
									ItemID: extractString(p, "itemId"),
									Text:   delta,
								})
							}
						case "item/started":
							item := extractMap(p, "item")
							itemID := extractString(item, "id")
							if itemID == "" {
								itemID = extractString(p, "itemId")
							}
							itemType := extractString(item, "type")
							if itemType != "agentMessage" && itemType != "userMessage" {
								emit(Event{
									Type:     EventTypeItemStarted,
									ItemID:   itemID,
									ItemKind: itemType,
									Title:    describeCodexItem(itemType, item),
									Command:  extractCommandString(item),
									Cwd:      extractString(item, "cwd"),
									Status:   "running",
								})
							}
						case "item/completed":
							item := extractMap(p, "item")
							itemID := extractString(item, "id")
							if itemID == "" {
								itemID = extractString(p, "itemId")
							}
							itemType := extractString(item, "type")
							if itemType == "agentMessage" {
								if txt := extractAgentMessageText(item); txt != "" {
									textMu.Lock()
									finalMessage = txt
									textMu.Unlock()
								}
							} else if itemType != "userMessage" {
								emit(Event{
									Type:     EventTypeItemCompleted,
									ItemID:   itemID,
									ItemKind: itemType,
									Title:    describeCodexItem(itemType, item),
									Command:  extractCommandString(item),
									Status:   extractString(item, "status"),
									Text:     extractString(item, "aggregatedOutput", "output", "summary"),
								})
							}
						case "turn/completed":
							st := extractString(p, "status")
							errMsg := extractNestedError(p)
							if turnObj := extractMap(p, "turn"); turnObj != nil {
								if st == "" {
									st = extractString(turnObj, "status")
								}
								if errMsg == "" {
									errMsg = extractNestedError(turnObj)
								}
							}
							if st == "" {
								st = "completed"
							}
							select {
							case turnDoneCh <- turnDoneInfo{status: st, errMsg: errMsg}:
							default:
							}
						case "error":
							msg := extractNestedError(p)
							if msg == "" {
								msg = trimmed
							}
							emit(Event{Type: EventTypeError, Text: msg})
						}
					}
				}
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					readErrCh <- err
				} else {
					readErrCh <- io.EOF
				}
				return
			}
		}
	}()

	// 1. JSON-RPC Handshake: initialize -> initialized
	initCtx, cancelInit := context.WithTimeout(ctx, 15*time.Second)
	_, err = callRPC(initCtx, "initialize", map[string]any{
		"clientInfo": map[string]any{
			"name":    "mingyue",
			"title":   "MingYue Portal",
			"version": config.Version,
		},
	})
	cancelInit()
	if err != nil {
		return nil, fmt.Errorf("codex initialize 失败: %w", err)
	}
	if err := sendJSON(map[string]any{
		"jsonrpc": "2.0",
		"method":  "initialized",
	}); err != nil {
		return nil, fmt.Errorf("codex initialized notification 失败: %w", err)
	}

	approvalPolicy := "on-request"
	if req.ApprovalMode == store.AgentApprovalModeUnattended {
		approvalPolicy = "never"
	}

	// 2. Start or resume thread
	buildThreadStartParams := func() map[string]any {
		p := map[string]any{
			"cwd":            req.WorkDir,
			"approvalPolicy": approvalPolicy,
		}
		if strings.TrimSpace(req.Model) != "" {
			p["model"] = strings.TrimSpace(req.Model)
		}
		return p
	}

	var threadConfig struct {
		Model string `json:"model"`
	}
	threadCtx, cancelThread := context.WithTimeout(ctx, 20*time.Second)
	if strings.TrimSpace(req.ExternalSessionID) != "" {
		resumeParams := map[string]any{
			"threadId":       req.ExternalSessionID,
			"cwd":            req.WorkDir,
			"approvalPolicy": approvalPolicy,
		}
		if strings.TrimSpace(req.Model) != "" {
			resumeParams["model"] = strings.TrimSpace(req.Model)
		}
		resRaw, err := callRPC(threadCtx, "thread/resume", resumeParams)
		cancelThread()
		if err != nil {
			// A new thread cannot interpret a delta from the expired one.
			if req.FreshContext == nil {
				return nil, fmt.Errorf("恢复会话失败且缺少任务上下文: %w", err)
			}
			req.Prompt, req.Attachments = req.FreshContext()
			req.ExternalSessionID = ""
			emit(Event{Type: EventTypeLog, Text: fmt.Sprintf("历史会话 %s 恢复失败，将创建新会话继续: %v", req.ExternalSessionID, err)})
			freshCtx, cancelFresh := context.WithTimeout(ctx, 20*time.Second)
			resRaw, err = callRPC(freshCtx, "thread/start", buildThreadStartParams())
			cancelFresh()
			if err != nil {
				return nil, fmt.Errorf("codex thread/start 失败: %w", err)
			}
		}
		_ = json.Unmarshal(resRaw, &threadConfig)
		threadID = extractThreadID(resRaw, req.ExternalSessionID)
	} else {
		resRaw, err := callRPC(threadCtx, "thread/start", buildThreadStartParams())
		cancelThread()
		if err != nil {
			return nil, fmt.Errorf("codex thread/start 失败: %w", err)
		}
		_ = json.Unmarshal(resRaw, &threadConfig)
		threadID = extractThreadID(resRaw, "")
	}
	if threadID == "" {
		return nil, errors.New("codex 未返回有效的 threadId")
	}

	// 3. Start turn (with optional model, reasoning effort, and multimodal localImage inputs)
	inputs := make([]map[string]any, 0, 1+len(req.Attachments))
	inputs = append(inputs, map[string]any{
		"type": "text",
		"text": req.Prompt,
	})
	for _, att := range req.Attachments {
		if att.IsImage && strings.TrimSpace(att.StoragePath) != "" {
			inputs = append(inputs, map[string]any{
				"type": "localImage",
				"path": att.StoragePath,
			})
		}
	}
	turnParams := map[string]any{
		"threadId": threadID,
		"cwd":      req.WorkDir,
		"input":    inputs,
	}
	if strings.TrimSpace(req.Model) != "" {
		turnParams["model"] = strings.TrimSpace(req.Model)
	}
	if strings.TrimSpace(req.ReasoningEffort) != "" {
		turnParams["effort"] = strings.TrimSpace(req.ReasoningEffort)
	}

	turnCtx, cancelTurn := context.WithTimeout(ctx, 20*time.Second)
	turnResRaw, err := callRPC(turnCtx, "turn/start", turnParams)
	cancelTurn()
	if err != nil {
		return nil, fmt.Errorf("codex turn/start 失败: %w", err)
	}
	turnID = extractTurnID(turnResRaw)
	sel := RunSelection{Requested: req.Model, Reported: threadConfig.Model, Effort: req.ReasoningEffort}
	if sel.Requested != "" {
		sel.Status = "accepted"
		if sel.Reported == sel.Requested {
			sel.Status = "confirmed"
		} else if sel.Reported != "" {
			sel.Status = "rejected"
		}
	}
	if sel.Requested != "" || sel.Reported != "" || sel.Effort != "" {
		emit(Event{Type: EventTypeSelection, Selection: &sel})
	}

	// 4. Wait for turn/completed, cancellation, or unexpected EOF
	select {
	case <-ctx.Done():
		if turnID != "" {
			intCtx, cancelInt := context.WithTimeout(context.Background(), 2*time.Second)
			_, _ = callRPC(intCtx, "turn/interrupt", map[string]any{
				"threadId": threadID,
				"turnId":   turnID,
			})
			cancelInt()
		}
		textMu.Lock()
		txt := finalMessage
		if txt == "" {
			txt = textBuf.String()
		}
		textMu.Unlock()
		return &TurnResult{
			ExternalSessionID: threadID,
			FinalText:         strings.TrimSpace(txt),
			Status:            store.AgentRunStatusCancelled,
		}, ctx.Err()

	case done := <-turnDoneCh:
		textMu.Lock()
		txt := finalMessage
		if txt == "" {
			txt = textBuf.String()
		}
		textMu.Unlock()

		status := store.AgentRunStatusCompleted
		switch strings.ToLower(done.status) {
		case "failed", "error":
			status = store.AgentRunStatusFailed
		case "interrupted", "cancelled", "canceled":
			status = store.AgentRunStatusCancelled
		}
		return &TurnResult{
			ExternalSessionID: threadID,
			FinalText:         strings.TrimSpace(txt),
			Status:            status,
			ErrorMessage:      done.errMsg,
		}, nil

	case rerr := <-readErrCh:
		textMu.Lock()
		txt := finalMessage
		if txt == "" {
			txt = textBuf.String()
		}
		textMu.Unlock()
		if errors.Is(rerr, io.EOF) && strings.TrimSpace(txt) != "" {
			return &TurnResult{
				ExternalSessionID: threadID,
				FinalText:         strings.TrimSpace(txt),
				Status:            store.AgentRunStatusCompleted,
			}, nil
		}
		return &TurnResult{
			ExternalSessionID: threadID,
			FinalText:         strings.TrimSpace(txt),
			Status:            store.AgentRunStatusFailed,
			ErrorMessage:      fmt.Sprintf("codex app-server 提前退出: %v", rerr),
		}, fmt.Errorf("codex app-server 提前退出: %w", rerr)
	}
}

func normalizeJSONID(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	return strings.Trim(s, `"`)
}

func extractThreadID(raw json.RawMessage, fallback string) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return fallback
	}
	if t := extractMap(m, "thread"); t != nil {
		if id := extractString(t, "id"); id != "" {
			return id
		}
	}
	if id := extractString(m, "threadId", "id"); id != "" {
		return id
	}
	return fallback
}

func extractTurnID(raw json.RawMessage) string {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if t := extractMap(m, "turn"); t != nil {
		if id := extractString(t, "id"); id != "" {
			return id
		}
	}
	return extractString(m, "turnId", "id")
}

func extractMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	sub, _ := v.(map[string]any)
	return sub
}

func extractString(m map[string]any, keys ...string) string {
	if m == nil {
		return ""
	}
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

func extractStringSlice(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	raw, ok := m[key]
	if !ok || raw == nil {
		return nil
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

func extractCommandString(m map[string]any) string {
	if m == nil {
		return ""
	}
	if s := extractString(m, "command", "cmd"); s != "" {
		return s
	}
	if arr := extractStringSlice(m, "command"); len(arr) > 0 {
		return strings.Join(arr, " ")
	}
	if arr := extractStringSlice(m, "parsedCmd"); len(arr) > 0 {
		return strings.Join(arr, " ")
	}
	return ""
}

func extractAgentMessageText(item map[string]any) string {
	if txt := extractString(item, "text"); txt != "" {
		return txt
	}
	if rawContent, ok := item["content"].([]any); ok {
		var sb strings.Builder
		for _, part := range rawContent {
			if pm, ok := part.(map[string]any); ok {
				if t := extractString(pm, "text"); t != "" {
					sb.WriteString(t)
				}
			}
		}
		return sb.String()
	}
	return ""
}

func extractNestedError(m map[string]any) string {
	if m == nil {
		return ""
	}
	if s := extractString(m, "message", "error"); s != "" {
		return s
	}
	if em := extractMap(m, "error"); em != nil {
		if s := extractString(em, "message", "additionalDetails"); s != "" {
			return s
		}
	}
	return ""
}

func describeCodexItem(itemType string, item map[string]any) string {
	switch itemType {
	case "commandExecution":
		if cmd := extractCommandString(item); cmd != "" {
			return "执行命令: " + cmd
		}
		return "执行终端命令"
	case "fileChange":
		if changes, ok := item["changes"].([]any); ok && len(changes) > 0 {
			return fmt.Sprintf("修改 %d 个文件", len(changes))
		}
		return "修改工作区文件"
	case "mcpToolCall":
		tool := extractString(item, "tool", "name")
		if tool != "" {
			return "调用工具: " + tool
		}
		return "调用 MCP 工具"
	case "webSearch":
		if q := extractString(item, "query"); q != "" {
			return "搜索: " + q
		}
		return "网络搜索"
	case "reasoning":
		return "思考分析"
	default:
		if itemType != "" {
			return itemType
		}
		return "执行步骤"
	}
}
