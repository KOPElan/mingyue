package anydrop

import (
	"context"
	"errors"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/store"
)

var (
	titleRe    = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	metaDescRe = regexp.MustCompile(`(?is)<meta[^>]+(?:name=["']description["']|property=["']og:description["'])[^>]+content=["']([^"']+)["']`)
)

// Service orchestrates Anydrop text/link/file transfers with real disk storage & SSE broadcast.
type Service struct {
	store      *store.Store
	fileMgr    *files.Manager
	storageDir string
	hub        *events.Hub
}

// NewService creates an Anydrop transfer service storing attachments under <home>/Anydrop by default.
func NewService(st *store.Store, fileMgr *files.Manager, storageDir string, hub *events.Hub) *Service {
	if storageDir == "" {
		storageDir = filepath.Join(fileMgr.DefaultHome(), "Anydrop")
	}
	return &Service{
		store:      st,
		fileMgr:    fileMgr,
		storageDir: storageDir,
		hub:        hub,
	}
}

// StorageDir returns the host directory where Anydrop attachments are stored.
func (s *Service) StorageDir() string {
	return s.storageDir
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
	if s.hub != nil {
		s.hub.Publish("anydrop.created", msg)
	}
	return msg, nil
}

// UploadStream streams an uploaded attachment directly to <storageDir>/YYYY-MM/ and records it inside topicID.
func (s *Service) UploadStream(ctx context.Context, topicID int64, filename, caption, userAgent string, r io.Reader) (*store.AnydropMessage, error) {
	monthDir := filepath.Join(s.storageDir, time.Now().Format("2006-01"))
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
	if s.hub != nil {
		s.hub.Publish("anydrop.created", msg)
	}
	return msg, nil
}

// Delete removes a message from SQLite and optionally removes the backing file on disk.
func (s *Service) Delete(ctx context.Context, id int64, deleteFile bool) error {
	removed, err := s.store.DeleteAnydropMessage(ctx, id)
	if err != nil {
		return err
	}
	if deleteFile {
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
		if deleteFile {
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

func (s *Service) safeRemoveManagedFile(filePath string) {
	if filePath == "" {
		return
	}
	cleanStorage := filepath.Clean(s.storageDir) + string(filepath.Separator)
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
