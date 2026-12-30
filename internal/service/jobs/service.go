// Package jobs records the progress of work already accepted by an application.
// Only the owning application can start, retry or cancel the underlying work.
package jobs

import (
	"context"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/service/notify"
	"github.com/KOPElan/mingyue/internal/store"
)

const (
	storeSync  = "store.sync"
	cliInstall = "cli.install"
)

type Service struct {
	db       *store.Store
	hub      *events.Hub
	notifier *notify.Service
}

func New(db *store.Store, hub *events.Hub, notifier *notify.Service) *Service {
	return &Service{db: db, hub: hub, notifier: notifier}
}

// Run serializes callbacks from independently completing workers in one batch.
type Run struct {
	mu      sync.Mutex
	service *Service
	owner   int64
	job     store.BackgroundJob
}

// Recording must not tie an accepted operation to the initiating HTTP request.
func (s *Service) start(owner int64, job store.BackgroundJob) *Run {
	if s == nil || s.db == nil || owner <= 0 || job.Total <= 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	record, err := s.db.CreateBackgroundJob(ctx, owner, job)
	if err != nil {
		log.Printf("record background job %s: %v", job.Kind, err)
		return nil
	}
	s.changed()
	return &Run{service: s, owner: owner, job: record}
}

func (s *Service) StartStoreSync(owner int64, total int) *Run {
	return s.start(owner, store.BackgroundJob{Kind: storeSync, Stage: "syncing", Total: total})
}

func (r *Run) SourceDone(success bool) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.job.Completed >= r.job.Total {
		return
	}
	r.job.Completed++
	if !success {
		r.job.Failed++
	}
	if r.job.Completed == r.job.Total {
		r.job.Status = "success"
		if r.job.Failed > 0 {
			r.job.Status = "failed"
		}
	}
	r.save()
}

// CLIProgress is called in order by a single accepted installer. Rejected
// requests (including duplicate clicks) never report a downloading stage.
func (s *Service) CLIProgress(owner int64, cli string) func(string) {
	switch cli {
	case "codex", "copilot", "antigravity":
	default:
		return func(string) {}
	}
	var run *Run
	return func(stage string) {
		if run == nil {
			if stage == "downloading" {
				run = s.start(owner, store.BackgroundJob{Kind: cliInstall, Target: cli, Stage: stage, Total: 1})
			}
			return
		}
		j := &run.job
		if j.Status != "running" {
			return
		}
		switch stage {
		case "installing":
			if j.Stage != "downloading" {
				return
			}
			j.Stage = stage
		case "verifying":
			if j.Stage != "installing" {
				return
			}
			j.Stage = stage
		case "success", "failed":
			j.Completed = 1
			j.Status = stage
			if stage == "failed" {
				j.Failed = 1
			}
		default:
			return
		}
		run.save()
	}
}

// Terminal updates and keyed notifications are idempotent. Give these writes
// a second chance after transient database contention. Never rerun application
// work, job creation or intermediate steps in response to a recording failure.
func writeResult(terminal bool, fn func(context.Context) error) error {
	attempt := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return fn(ctx)
	}
	err := attempt()
	if err != nil && terminal {
		time.Sleep(200 * time.Millisecond)
		return attempt()
	}
	return err
}

func (r *Run) save() {
	var ok bool
	err := writeResult(r.job.Status != "running", func(ctx context.Context) error {
		var err error
		ok, err = r.service.db.UpdateBackgroundJob(ctx, r.owner, r.job)
		return err
	})
	if err != nil {
		log.Printf("update background job %d: %v", r.job.ID, err)
		return
	}
	if !ok {
		return
	}
	r.service.changed()
	r.service.notifyOutcome(r.job)
}

// Recover runs only when starting the HTTP service. Opening the database for
// a CLI command or a backup must not interrupt the server's active work.
func (s *Service) Recover(ctx context.Context) {
	if s == nil || s.db == nil {
		return
	}
	records, err := s.db.InterruptBackgroundJobs(ctx)
	if err != nil {
		log.Printf("recover background jobs: %v", err)
		return
	}
	if len(records) > 0 {
		s.changed()
	}
	for _, record := range records {
		s.notifyOutcome(record)
	}
}

func (s *Service) changed() {
	if s.hub != nil {
		// Send only an invalidation. The authenticated GET applies ownership.
		s.hub.Publish("jobs.changed", struct{}{})
	}
}

func (s *Service) notifyOutcome(job store.BackgroundJob) {
	// Successful runs are visible in history without adding unread badges
	// for routine automatic store refreshes. Alerts may reach a webhook.
	if s.notifier == nil || (job.Status != "failed" && job.Status != "interrupted") {
		return
	}
	event := notify.Event{
		Key: strconv.FormatInt(job.ID, 10), Level: "error", Category: "jobs",
		Source: job.Kind, Message: "请打开应用查看状态。",
	}
	switch job.Kind {
	case storeSync:
		event.Title = "应用商店刷新失败"
		event.Link = "/apps/store"
		if job.Status == "interrupted" {
			event.Title = "应用商店刷新中断"
		}
	case cliInstall:
		event.Title = "Agent CLI 安装失败"
		event.Link = "/system/agents"
		if job.Status == "interrupted" {
			event.Title = "Agent CLI 安装中断"
		}
	default:
		return
	}
	if job.Status == "interrupted" {
		event.Level = "warning"
		event.Message = "服务已重启，请先检查当前状态。"
	}
	if err := writeResult(true, func(ctx context.Context) error {
		_, err := s.notifier.Publish(ctx, event)
		return err
	}); err != nil {
		log.Printf("notify background job %d: %v", job.ID, err)
	}
}
