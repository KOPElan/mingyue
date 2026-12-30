package anydrop

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/service/notify"
	"github.com/KOPElan/mingyue/internal/store"
)

var (
	titleRe    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	metaDescRe = regexp.MustCompile(`(?is)<meta[^>]+(?:name=["']description["']|property=["']og:description["'])[^>]+content=["']([^"']+)["']`)
)

// MigrateResult summarizes an Anydrop storage directory migration.
type MigrateResult struct {
	OldDir          string `json:"old_dir"`
	NewDir          string `json:"new_dir"`
	MovedFiles      int    `json:"moved_files"`
	UpdatedMessages int64  `json:"updated_messages"`
	TotalBytes      int64  `json:"total_bytes"`
}

// Service orchestrates Anydrop text/link/file transfers with real disk storage & SSE broadcast.
type Service struct {
	mu         sync.RWMutex
	store      *store.Store
	fileMgr    *files.Manager
	storageDir string
	hub        *events.Hub
	notifier   *notify.Service
}

// NewService creates an Anydrop transfer service storing attachments under <home>/Anydrop by default.
func NewService(st *store.Store, fileMgr *files.Manager, storageDir string, hub *events.Hub) *Service {
	if storageDir == "" {
		storageDir = filepath.Join(fileMgr.DefaultHome(), "Anydrop")
	}
	storageDir = filepath.Clean(storageDir)
	return &Service{
		store:      st,
		fileMgr:    fileMgr,
		storageDir: storageDir,
		hub:        hub,
	}
}

// SetNotifier enables persistent alerts for this service when wiring the server.
func (s *Service) SetNotifier(notifier *notify.Service) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifier = notifier
}

func (s *Service) messageCreated(ctx context.Context, msg *store.AnydropMessage) {
	// Consumers refresh the conversation. Keep clipboard text and file metadata
	// out of both the event stream and forwarded alerts.
	if s.hub != nil {
		s.hub.Publish("anydrop.created", map[string]int64{"id": msg.ID, "topic_id": msg.TopicID})
	}
	s.mu.RLock()
	notifier := s.notifier
	s.mu.RUnlock()
	if notifier == nil {
		return
	}
	// The transfer is already committed. A disconnected client or alert failure
	// must not make the sender retry the transfer.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_, err := notifier.Publish(ctx, notify.Event{
		Key:    fmt.Sprintf("message.%d", msg.ID),
		Source: "anydrop", Category: "anydrop", Level: "info",
		Title: "Anydrop", Message: "收到新消息",
		Link: fmt.Sprintf("/apps/anydrop?topic=%d&message=%d", msg.TopicID, msg.ID),
	})
	if err != nil {
		slog.Warn("anydrop notification failed", "message_id", msg.ID, "error", err)
	}
}

// StorageDir returns the host directory where Anydrop attachments are stored.
func (s *Service) StorageDir() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.storageDir
}

// SetStorageDir updates the active attachment storage directory at runtime.
func (s *Service) SetStorageDir(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	s.mu.Lock()
	s.storageDir = filepath.Clean(dir)
	s.mu.Unlock()
	if s.fileMgr != nil {
		s.fileMgr.SetAnydropDir(dir)
	}
}

// MigrateStorageDir validates targetDir, optionally moves all existing attachments from
// the current directory into targetDir (handling cross-device moves), updates SQLite file paths,
// and hot-switches the active Anydrop storage directory.
func (s *Service) MigrateStorageDir(ctx context.Context, rawTargetDir string, moveFiles bool) (*MigrateResult, error) {
	targetDir := strings.TrimSpace(rawTargetDir)
	if targetDir == "" {
		return nil, errors.New("目标存储目录不能为空")
	}
	if strings.HasPrefix(targetDir, "~/") || strings.HasPrefix(targetDir, "~\\") {
		targetDir = filepath.Join(s.fileMgr.DefaultHome(), targetDir[2:])
	} else if targetDir == "~" {
		targetDir = s.fileMgr.DefaultHome()
	}
	if !filepath.IsAbs(targetDir) {
		return nil, errors.New("目标存储目录必须是绝对路径")
	}
	targetDir = filepath.Clean(targetDir)
	if targetDir == "/" {
		return nil, errors.New("不能将系统根目录 / 作为 Anydrop 存储目录")
	}

	oldDir := s.StorageDir()
	if oldDir == targetDir {
		return &MigrateResult{OldDir: oldDir, NewDir: targetDir}, nil
	}

	// Prevent migrating into a subdirectory of itself to avoid infinite walk loops.
	oldSlash := filepath.ToSlash(oldDir) + "/"
	newSlash := filepath.ToSlash(targetDir) + "/"
	if moveFiles && (strings.HasPrefix(newSlash, oldSlash) || strings.HasPrefix(oldSlash, newSlash)) {
		return nil, errors.New("目标目录与原目录存在父子嵌套关系，请先迁移到独立目录")
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, errors.New("无法创建目标目录（请检查目录权限）: " + err.Error())
	}
	// Verify write permission in targetDir before moving anything.
	probe, err := os.CreateTemp(targetDir, ".mingyue-write-probe-*")
	if err != nil {
		return nil, errors.New("当前运行用户对目标目录没有写入权限: " + err.Error())
	}
	probeName := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probeName)

	res := &MigrateResult{
		OldDir: oldDir,
		NewDir: targetDir,
	}

	if moveFiles {
		if info, statErr := os.Stat(oldDir); statErr == nil && info.IsDir() {
			walkErr := filepath.Walk(oldDir, func(path string, fi os.FileInfo, err error) error {
				if err != nil || fi == nil || fi.IsDir() {
					return nil
				}
				rel, rerr := filepath.Rel(oldDir, path)
				if rerr != nil {
					return rerr
				}
				dst := filepath.Join(targetDir, rel)
				if mkErr := os.MkdirAll(filepath.Dir(dst), 0o755); mkErr != nil {
					return mkErr
				}
				if mvErr := moveFileCrossFS(path, dst); mvErr != nil {
					return mvErr
				}
				res.MovedFiles++
				res.TotalBytes += fi.Size()
				return nil
			})
			if walkErr != nil {
				return res, errors.New("迁移文件过程中出错: " + walkErr.Error())
			}
			// Clean up empty subdirectories under oldDir (best-effort).
			_ = removeEmptySubdirs(oldDir)
		}
		if s.store != nil {
			updated, dbErr := s.store.MigrateAnydropFilePaths(ctx, oldDir, targetDir)
			if dbErr != nil {
				return res, dbErr
			}
			res.UpdatedMessages = updated
		}
	}

	s.SetStorageDir(targetDir)
	return res, nil
}

func moveFileCrossFS(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		_ = in.Close()
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = in.Close()
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	_ = in.Close()
	if err := out.Close(); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return os.Remove(src)
}

func removeEmptySubdirs(root string) error {
	var dirs []string
	_ = filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi != nil && fi.IsDir() && p != root {
			dirs = append(dirs, p)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Remove(dirs[i])
	}
	return nil
}

// SendText creates a text or link message inside topicID, auto-fetching link metadata when appropriate.
func (s *Service) SendText(ctx context.Context, topicID int64, rawContent, userAgent string) (*store.AnydropMessage, error) {
	content := strings.TrimSpace(rawContent)
	if content == "" {
		return nil, errors.New("消息内容不能为空")
	}

	kind := "text"
	linkTitle := ""
	linkDesc := ""

	if isStandaloneURL(content) {
		kind = "link"
		linkTitle, linkDesc = fetchLinkMetadata(ctx, content)
	}

	msg, err := s.store.CreateAnydropMessage(ctx, store.CreateAnydropInput{
		TopicID:     topicID,
		Kind:        kind,
		Content:     content,
		LinkTitle:   linkTitle,
		LinkDesc:    linkDesc,
		DeviceLabel: detectDeviceLabel(userAgent),
	})
	if err != nil {
		return nil, err
	}
	s.messageCreated(ctx, msg)
	return msg, nil
}

// UploadStream streams an uploaded attachment directly to <storageDir>/YYYY-MM/ and records it inside topicID.
func (s *Service) UploadStream(ctx context.Context, topicID int64, filename, caption, userAgent string, r io.Reader) (*store.AnydropMessage, error) {
	monthDir := filepath.Join(s.StorageDir(), time.Now().Format("2006-01"))
	entry, err := s.fileMgr.SaveStream(monthDir, filename, r)
	if err != nil {
		return nil, err
	}

	kind := "file"
	switch entry.Category {
	case "image":
		kind = "image"
	case "video":
		kind = "video"
	}

	msg, err := s.store.CreateAnydropMessage(ctx, store.CreateAnydropInput{
		TopicID:     topicID,
		Kind:        kind,
		Content:     strings.TrimSpace(caption),
		FileName:    entry.Name,
		FilePath:    entry.Path,
		FileSize:    entry.Size,
		MimeType:    entry.MimeType,
		DeviceLabel: detectDeviceLabel(userAgent),
	})
	if err != nil {
		_ = os.Remove(entry.Path)
		return nil, err
	}
	s.messageCreated(ctx, msg)
	return msg, nil
}

var ErrInvalidReference = errors.New("请确认所选服务器文件均可读取且未重复选择")

// SendReferences validates the entire batch before writing any messages. It
// never copies the files. Downloads must reopen them under the current policy.
func (s *Service) SendReferences(ctx context.Context, topicID int64, paths []string, userAgent string) ([]store.AnydropMessage, error) {
	if len(paths) == 0 || len(paths) > 64 {
		return nil, ErrInvalidReference
	}
	refs := make([]store.FileReference, 0, len(paths))
	seen := make(map[string]bool, len(paths))
	for _, path := range paths {
		if seen[path] {
			return nil, ErrInvalidReference
		}
		seen[path] = true
		f, info, err := s.fileMgr.OpenReference(ctx, path)
		if err != nil {
			return nil, ErrInvalidReference
		}
		_ = f.Close()
		refs = append(refs, store.FileReference{Path: path, Name: filepath.Base(path), Size: info.Size()})
	}
	messages, err := s.store.CreateAnydropReferences(ctx, topicID, refs, detectDeviceLabel(userAgent))
	if err != nil {
		return nil, err
	}
	// All messages are visible in one refresh. Send one alert for the batch.
	s.messageCreated(ctx, &messages[len(messages)-1])
	return messages, nil
}

// Delete removes a message from SQLite and optionally removes the backing file on disk.
func (s *Service) Delete(ctx context.Context, id int64, deleteFile bool) error {
	removed, err := s.store.DeleteAnydropMessage(ctx, id)
	if err != nil {
		return err
	}
	if deleteFile && !removed.IsReference {
		s.safeRemoveManagedFile(removed.FilePath)
	}
	if s.hub != nil {
		s.hub.Publish("anydrop.deleted", map[string]any{"id": id, "topic_id": removed.TopicID})
	}
	return nil
}

// BatchDelete removes multiple messages and optionally cleans up their managed attachment files.
func (s *Service) BatchDelete(ctx context.Context, ids []int64, deleteFile bool) int {
	deleted := 0
	for _, id := range ids {
		removed, err := s.store.DeleteAnydropMessage(ctx, id)
		if err != nil {
			continue
		}
		if deleteFile && !removed.IsReference {
			s.safeRemoveManagedFile(removed.FilePath)
		}
		deleted++
	}
	if deleted > 0 && s.hub != nil {
		s.hub.Publish("anydrop.deleted", map[string]any{"batch_count": deleted})
	}
	return deleted
}

// DeleteTopic deletes a non-default topic, all its messages, and optionally backing attachment files.
func (s *Service) DeleteTopic(ctx context.Context, topicID int64, deleteFiles bool) error {
	msgs, err := s.store.DeleteAnydropTopic(ctx, topicID)
	if err != nil {
		return err
	}
	if deleteFiles {
		for _, m := range msgs {
			s.safeRemoveManagedFile(m.FilePath)
		}
	}
	if s.hub != nil {
		s.hub.Publish("anydrop.deleted", map[string]any{"topic_id": topicID})
	}
	return nil
}

// ClearTopicMessages removes all history messages and optionally backing files from a topic while keeping the topic.
func (s *Service) ClearTopicMessages(ctx context.Context, topicID int64, deleteFiles bool) (int64, error) {
	paths, deleted, err := s.store.ClearAnydropTopicMessages(ctx, topicID)
	if err != nil {
		return 0, err
	}
	if deleteFiles {
		for _, fp := range paths {
			s.safeRemoveManagedFile(fp)
		}
	}
	if s.hub != nil {
		s.hub.Publish("anydrop.deleted", map[string]any{"topic_id": topicID, "cleared": deleted})
	}
	return deleted, nil
}

func (s *Service) safeRemoveManagedFile(filePath string) {
	if filePath == "" {
		return
	}
	cleanStorage := filepath.Clean(s.StorageDir()) + string(filepath.Separator)
	cleanFile := filepath.Clean(filePath)
	if strings.HasPrefix(cleanFile, cleanStorage) {
		_ = os.Remove(cleanFile)
	}
}

func isStandaloneURL(s string) bool {
	if strings.ContainsAny(s, " \t\n\r") {
		return false
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// fetchLinkMetadata safely extracts page title & description from public URLs only (SSRF guarded).
func fetchLinkMetadata(ctx context.Context, rawURL string) (string, string) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", ""
	}
	fallbackTitle := u.Host

	host := u.Hostname()
	if isPrivateOrLocalHost(host) {
		return fallbackTitle, ""
	}

	reqCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()

	client := &http.Client{
		Timeout: 2500 * time.Millisecond,
		Transport: &http.Transport{
			DialContext: func(dctx context.Context, network, addr string) (net.Conn, error) {
				h, _, err := net.SplitHostPort(addr)
				if err != nil || isPrivateOrLocalHost(h) {
					return nil, errors.New("blocked private address")
				}
				return (&net.Dialer{Timeout: 1500 * time.Millisecond}).DialContext(dctx, network, addr)
			},
		},
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fallbackTitle, ""
	}
	req.Header.Set("User-Agent", "MingYue-Anydrop/3.0")

	resp, err := client.Do(req)
	if err != nil {
		return fallbackTitle, ""
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 || !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		return fallbackTitle, ""
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	if err != nil {
		return fallbackTitle, ""
	}
	body := string(bodyBytes)

	title := fallbackTitle
	if m := titleRe.FindStringSubmatch(body); len(m) >= 2 {
		if t := strings.TrimSpace(html.UnescapeString(m[1])); t != "" {
			title = truncateRunes(t, 120)
		}
	}
	desc := ""
	if m := metaDescRe.FindStringSubmatch(body); len(m) >= 2 {
		desc = truncateRunes(strings.TrimSpace(html.UnescapeString(m[1])), 240)
	}
	return title, desc
}

func isPrivateOrLocalHost(host string) bool {
	lower := strings.ToLower(strings.TrimSpace(host))
	if lower == "" || lower == "localhost" || strings.HasSuffix(lower, ".local") {
		return true
	}
	if ip := net.ParseIP(lower); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
	}
	ips, err := net.LookupIP(lower)
	if err != nil || len(ips) == 0 {
		return true
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return true
		}
	}
	return false
}

func detectDeviceLabel(ua string) string {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "iphone"):
		return "iPhone"
	case strings.Contains(l, "ipad"):
		return "iPad"
	case strings.Contains(l, "android"):
		return "Android"
	case strings.Contains(l, "macintosh") || strings.Contains(l, "mac os"):
		return "macOS"
	case strings.Contains(l, "windows"):
		return "Windows"
	case strings.Contains(l, "linux"):
		return "Linux"
	default:
		return "Web 终端"
	}
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
