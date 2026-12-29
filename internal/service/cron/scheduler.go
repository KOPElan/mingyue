package cron

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/store"
)

const maxOutputBytes = 32 * 1024

// Schedule represents a parsed standard 5-field cron expression or @every interval.
type Schedule struct {
	raw      string
	everyMin int
	minute   [60]bool
	hour     [24]bool
	dom      [32]bool
	month    [13]bool
	dow      [7]bool
	domWild  bool
	dowWild  bool
}

// ParseSchedule parses standard 5-field cron expressions (`min hour dom month dow`)
// as well as shortcuts (`@hourly`, `@daily`, `@midnight`, `@weekly`, `@monthly`, `@every 5m`).
func ParseSchedule(raw string) (*Schedule, error) {
	expr := strings.TrimSpace(raw)
	if expr == "" {
		return nil, errors.New("Cron 表达式不能为空")
	}

	switch strings.ToLower(expr) {
	case "@hourly":
		expr = "0 * * * *"
	case "@daily", "@midnight":
		expr = "0 0 * * *"
	case "@weekly":
		expr = "0 0 * * 0"
	case "@monthly":
		expr = "0 0 1 * *"
	default:
		if strings.HasPrefix(strings.ToLower(expr), "@every ") {
			durStr := strings.TrimSpace(expr[len("@every "):])
			d, err := time.ParseDuration(durStr)
			if err != nil || d < time.Minute {
				return nil, errors.New("@every 间隔格式无效或小于 1 分钟（例如 @every 15m 或 @every 2h）")
			}
			mins := int(d / time.Minute)
			if mins <= 0 {
				return nil, errors.New("@every 间隔必须至少 1 分钟")
			}
			return &Schedule{raw: raw, everyMin: mins}, nil
		}
	}

	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("Cron 表达式需为 5 段 (分 时 日 月 周) 或 @hourly/@daily/@every，收到 %d 段", len(fields))
	}

	s := &Schedule{
		raw:     raw,
		domWild: fields[2] == "*",
		dowWild: fields[4] == "*",
	}
	if err := parseField(fields[0], 0, 59, s.minute[:]); err != nil {
		return nil, fmt.Errorf("分钟字段无效: %w", err)
	}
	if err := parseField(fields[1], 0, 23, s.hour[:]); err != nil {
		return nil, fmt.Errorf("小时字段无效: %w", err)
	}
	if err := parseField(fields[2], 1, 31, s.dom[:]); err != nil {
		return nil, fmt.Errorf("日期字段无效: %w", err)
	}
	if err := parseField(fields[3], 1, 12, s.month[:]); err != nil {
		return nil, fmt.Errorf("月份字段无效: %w", err)
	}
	// Accept 7 as Sunday (0) in dow field.
	var dowTmp [8]bool
	if err := parseField(fields[4], 0, 7, dowTmp[:]); err != nil {
		return nil, fmt.Errorf("星期字段无效: %w", err)
	}
	for i := 0; i < 7; i++ {
		s.dow[i] = dowTmp[i]
	}
	if dowTmp[7] {
		s.dow[0] = true
	}
	return s, nil
}

func parseField(field string, minVal, maxVal int, target []bool) error {
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return errors.New("包含空段")
		}
		step := 1
		rangePart := part
		if strings.Contains(part, "/") {
			pieces := strings.Split(part, "/")
			if len(pieces) != 2 {
				return fmt.Errorf("步长语法错误: %q", part)
			}
			rangePart = pieces[0]
			st, err := strconv.Atoi(pieces[1])
			if err != nil || st <= 0 {
				return fmt.Errorf("步长必须为正整数: %q", part)
			}
			step = st
		}

		start, end := minVal, maxVal
		switch {
		case rangePart == "*":
			// full range
		case strings.Contains(rangePart, "-"):
			bounds := strings.Split(rangePart, "-")
			if len(bounds) != 2 {
				return fmt.Errorf("范围语法错误: %q", part)
			}
			a, err1 := strconv.Atoi(bounds[0])
			b, err2 := strconv.Atoi(bounds[1])
			if err1 != nil || err2 != nil || a < minVal || b > maxVal || a > b {
				return fmt.Errorf("范围越界 (%d-%d): %q", minVal, maxVal, part)
			}
			start, end = a, b
		default:
			v, err := strconv.Atoi(rangePart)
			if err != nil || v < minVal || v > maxVal {
				return fmt.Errorf("数值越界 (%d-%d): %q", minVal, maxVal, part)
			}
			start = v
			if strings.Contains(part, "/") {
				end = maxVal
			} else {
				end = v
			}
		}

		for v := start; v <= end; v += step {
			target[v] = true
		}
	}
	return nil
}

// Matches returns true if t (truncated to minute) satisfies this schedule.
func (s *Schedule) Matches(t time.Time) bool {
	if s.everyMin > 0 {
		epochMin := t.Unix() / 60
		return epochMin%int64(s.everyMin) == 0
	}
	if !s.minute[t.Minute()] || !s.hour[t.Hour()] || !s.month[int(t.Month())] {
		return false
	}
	domMatch := s.dom[t.Day()]
	dowMatch := s.dow[int(t.Weekday())]
	if !s.domWild && !s.dowWild {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

// NextRun computes the next matching minute strictly after from (within 1 year).
func (s *Schedule) NextRun(from time.Time) time.Time {
	cand := from.Truncate(time.Minute).Add(time.Minute)
	if s.everyMin > 0 {
		epochMin := cand.Unix() / 60
		rem := epochMin % int64(s.everyMin)
		if rem != 0 {
			cand = cand.Add(time.Duration(int64(s.everyMin)-rem) * time.Minute)
		}
		return cand
	}

	limit := cand.Add(366 * 24 * time.Hour)
	for !cand.After(limit) {
		if !s.month[int(cand.Month())] {
			cand = time.Date(cand.Year(), cand.Month()+1, 1, 0, 0, 0, 0, cand.Location())
			continue
		}
		domMatch := s.dom[cand.Day()]
		dowMatch := s.dow[int(cand.Weekday())]
		dayOK := (domMatch && dowMatch) || (!s.domWild && !s.dowWild && (domMatch || dowMatch))
		if !dayOK {
			cand = time.Date(cand.Year(), cand.Month(), cand.Day()+1, 0, 0, 0, 0, cand.Location())
			continue
		}
		if !s.hour[cand.Hour()] {
			cand = time.Date(cand.Year(), cand.Month(), cand.Day(), cand.Hour()+1, 0, 0, 0, cand.Location())
			continue
		}
		if !s.minute[cand.Minute()] {
			cand = cand.Add(time.Minute)
			continue
		}
		return cand
	}
	return time.Time{}
}

// Scheduler runs due SQLite-persisted cron tasks under the regular server OS user.
type Scheduler struct {
	store      *store.Store
	hub        *events.Hub
	httpClient *http.Client
	onFailure  func(ctx context.Context, task store.CronTask, run store.CronRun)
	mu         sync.Mutex
	running    map[int64]bool
}

// SetFailureHook registers a callback invoked whenever a cron task finishes with failed status.
func (s *Scheduler) SetFailureHook(fn func(ctx context.Context, task store.CronTask, run store.CronRun)) {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.onFailure = fn
	s.mu.Unlock()
}

// NewScheduler constructs a built-in zero-privilege Cron scheduler.
func NewScheduler(st *store.Store, hub *events.Hub) *Scheduler {
	return &Scheduler{
		store:      st,
		hub:        hub,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		running:    make(map[int64]bool),
	}
}

// Start runs a minute-aligned background loop until ctx is cancelled.
func (s *Scheduler) Start(ctx context.Context) {
	if s == nil || s.store == nil {
		return
	}
	go func() {
		for {
			now := time.Now()
			nextTick := now.Truncate(time.Minute).Add(time.Minute)
			wait := time.Until(nextTick)
			if wait < 50*time.Millisecond {
				wait = 50 * time.Millisecond
			}
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case tickTime := <-timer.C:
				s.dispatchDueTasks(ctx, tickTime)
			}
		}
	}()
}

func (s *Scheduler) dispatchDueTasks(ctx context.Context, tickTime time.Time) {
	tasks, err := s.store.ListCronTasks(ctx)
	if err != nil {
		return
	}
	for _, task := range tasks {
		if !task.Enabled {
			continue
		}
		sched, err := ParseSchedule(task.Schedule)
		if err != nil {
			continue
		}
		if sched.Matches(tickTime) {
			go func(t store.CronTask) {
				_, _ = s.ExecuteTask(ctx, t)
			}(task)
		}
	}
}

// RunNow loads a task by ID and executes it immediately.
func (s *Scheduler) RunNow(ctx context.Context, taskID int64) (*store.CronRun, error) {
	task, err := s.store.GetCronTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.SystemKey != "" || task.Kind == "internal" {
		return nil, store.ErrSystemTask
	}
	return s.ExecuteTask(ctx, *task)
}

// ExecuteTask runs a system handler, shell or webhook with timeout & 32KB output capping.
func (s *Scheduler) ExecuteTask(ctx context.Context, task store.CronTask) (*store.CronRun, error) {
	s.mu.Lock()
	if s.running[task.ID] {
		s.mu.Unlock()
		return nil, errors.New("该计划任务正在执行中，请稍候")
	}
	s.running[task.ID] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.running, task.ID)
		s.mu.Unlock()
	}()

	_ = s.store.MarkCronTaskRunning(ctx, task.ID)
	s.publishUpdate(task.ID, "running")

	timeout := time.Duration(task.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 300 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	started := time.Now().UTC()
	var (
		exitCode int
		output   string
		runErr   error
	)

	// Never interpret a system task or an unknown kind as a command.
	switch {
	case task.SystemKey == store.AttachmentCleanupKey && task.Kind == "internal":
		var result store.CleanupResult
		result, runErr = s.store.CleanAttachments(runCtx, started)
		output = fmt.Sprintf("expired_refs=%d removed_objects=%d freed_bytes=%d", result.Expired, result.Removed, result.Bytes)
		if runErr != nil {
			exitCode = 1
			output += " (cleanup incomplete, retry next hour)"
		}
	case task.SystemKey == "" && task.Kind == "webhook":
		exitCode, output, runErr = s.runWebhook(runCtx, task)
	case task.SystemKey == "" && task.Kind == "shell":
		exitCode, output, runErr = s.runShell(runCtx, task)
	default:
		exitCode, runErr = 1, errors.New("未知计划任务类型")
	}

	finished := time.Now().UTC()
	status := "success"
	if runErr != nil {
		status = "failed"
		if output == "" {
			output = runErr.Error()
		}
	}

	rec, err := s.store.RecordCronRun(context.Background(), store.CronRun{
		TaskID:     task.ID,
		Status:     status,
		ExitCode:   exitCode,
		Output:     output,
		DurationMs: finished.Sub(started).Milliseconds(),
		StartedAt:  started.Format(time.RFC3339),
		FinishedAt: finished.Format(time.RFC3339),
	})
	s.publishUpdate(task.ID, status)
	if status == "failed" && rec != nil {
		s.mu.Lock()
		hook := s.onFailure
		s.mu.Unlock()
		if hook != nil {
			go hook(context.Background(), task, *rec)
		}
	}
	return rec, err
}

func (s *Scheduler) runShell(ctx context.Context, task store.CronTask) (int, string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", task.Command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", task.Command)
	}
	if task.WorkDir != "" {
		cmd.Dir = task.WorkDir
	}

	buf := &cappedBuffer{limit: maxOutputBytes}
	cmd.Stdout = buf
	cmd.Stderr = buf

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}
	out := buf.String()
	if ctx.Err() == context.DeadlineExceeded {
		out += fmt.Sprintf("\n[timeout: exceeded %ds]", task.TimeoutSec)
	}
	return exitCode, out, err
}

func (s *Scheduler) runWebhook(ctx context.Context, task store.CronTask) (int, string, error) {
	method := task.WebhookMethod
	if method == "" {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, task.WebhookURL, nil)
	if err != nil {
		return -1, err.Error(), err
	}
	req.Header.Set("User-Agent", "MingYue-Cron/3")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return -1, err.Error(), err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxOutputBytes))
	summary := fmt.Sprintf("HTTP %d %s\n%s", resp.StatusCode, http.StatusText(resp.StatusCode), string(bodyBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, summary, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, summary, nil
}

func (s *Scheduler) publishUpdate(taskID int64, status string) {
	if s.hub == nil || s.hub.SubscriberCount() == 0 {
		return
	}
	s.hub.Publish("cron.updated", map[string]any{
		"task_id": taskID,
		"status":  status,
	})
}

type cappedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	origLen := len(p)
	remaining := c.limit - c.buf.Len()
	if remaining <= 0 {
		c.truncated = true
		return origLen, nil
	}
	if len(p) > remaining {
		c.buf.Write(p[:remaining])
		c.truncated = true
	} else {
		c.buf.Write(p)
	}
	return origLen, nil
}

func (c *cappedBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.truncated {
		return c.buf.String() + "\n...[output truncated at 32KB]..."
	}
	return c.buf.String()
}
