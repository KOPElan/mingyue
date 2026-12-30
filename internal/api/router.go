package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/helper"
	"github.com/KOPElan/mingyue/internal/platform"
	"github.com/KOPElan/mingyue/internal/ratelimit"
	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/KOPElan/mingyue/internal/service/anydrop"
	"github.com/KOPElan/mingyue/internal/service/cron"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/service/jobs"
	"github.com/KOPElan/mingyue/internal/service/notify"
	"github.com/KOPElan/mingyue/internal/service/terminal"
	"github.com/KOPElan/mingyue/internal/store"
	"github.com/KOPElan/mingyue/web"
)

const sessionCookieName = "mingyue_session"

type ctxKey int

const (
	userContextKey       ctxKey = 1
	tokenScopeContextKey ctxKey = 2
)

// Dependencies bundles all runtime services required by the HTTP server.
type Dependencies struct {
	Paths           config.Paths
	Store           *store.Store
	Monitor         *platform.Monitor
	HelperClient    *helper.Client
	AuditLogger     audit.Logger
	EventHub        *events.Hub
	FileManager     *files.Manager
	AnydropService  *anydrop.Service
	TerminalManager *terminal.Manager
	CronScheduler   *cron.Scheduler
	Notifier        *notify.Service
	AgentManager    *agents.Manager
}

// Server wraps the HTTP router, Huma OpenAPI instance, and background SSE poller.
type Server struct {
	Router       chi.Router
	HumaAPI      huma.API
	deps         Dependencies
	iconLib      *iconLibraryState
	weatherCache *weatherCache
	appStore     *appStoreRuntime
	jobs         *jobs.Service
	mobileAuth   *mobileAuthState
}

// NewServer wires all routes, authentication/CSRF middleware, SSE stream, WebDAV, and embedded SPA assets.
func NewServer(deps Dependencies) (*Server, error) {
	if deps.Monitor == nil {
		deps.Monitor = platform.NewMonitor()
	}
	if deps.EventHub == nil {
		deps.EventHub = events.NewHub()
	}
	if deps.FileManager == nil {
		deps.FileManager = files.NewManager("")
	}
	if deps.AnydropService == nil {
		deps.AnydropService = anydrop.NewService(deps.Store, deps.FileManager, "", deps.EventHub)
	}
	if deps.TerminalManager == nil {
		deps.TerminalManager = terminal.NewManager()
	}
	if deps.CronScheduler == nil {
		deps.CronScheduler = cron.NewScheduler(deps.Store, deps.EventHub)
	}
	if deps.Notifier == nil {
		deps.Notifier = notify.NewService(deps.Store, deps.EventHub)
	}
	if deps.AgentManager == nil {
		deps.AgentManager = agents.NewManager(deps.Store, deps.EventHub, deps.Notifier, deps.Paths.DataDir)
	}
	deps.CronScheduler.SetFailureHook(deps.Notifier.NotifyCronFailure)
	deps.AnydropService.SetNotifier(deps.Notifier)

	if deps.Store != nil {
		defAnydrop := filepath.Join(deps.FileManager.DefaultHome(), "Anydrop")
		if appCfg, err := deps.Store.GetAppSettings(context.Background(), defAnydrop); err == nil {
			deps.FileManager.SetAllowSystemDirs(appCfg.FilesAllowSystemDirs)
			if appCfg.AnydropStorageDir != "" {
				deps.FileManager.SetAnydropDir(appCfg.AnydropStorageDir)
				deps.AnydropService.SetStorageDir(appCfg.AnydropStorageDir)
			}
		}
	}

	mobileAuth := newMobileAuthState()

	r := chi.NewRouter()
	r.Use(securityHeadersMiddleware)
	r.Use(csrfProtectionMiddleware)
	r.Use(loginRateLimitMiddleware(ratelimit.NewLogin()))
	r.Use(sessionContextMiddleware(deps.Store, mobileAuth))

	// Mount built-in zero-dependency WebDAV at /dav (uses Basic Auth, exempt from browser CSRF/Cookie).
	davHandler := files.NewWebDAVServer(deps.Store)
	r.Handle("/dav", davHandler)
	r.Handle("/dav/*", davHandler)

	humaCfg := huma.DefaultConfig("MingYue Private Linux Manager API", config.Version)
	humaCfg.Info.Description = "Single-host private Linux cloud portal & privileged helper management API."
	humaCfg.DocsPath = "/api/docs"
	humaCfg.OpenAPIPath = "/openapi"

	humaAPI := humachi.New(r, humaCfg)

	s := &Server{
		Router:     r,
		HumaAPI:    humaAPI,
		deps:       deps,
		mobileAuth: mobileAuth,
		jobs:       jobs.New(deps.Store, deps.EventHub, deps.Notifier),
	}

	s.registerHealthRoutes()
	s.registerAuthRoutes()
	s.registerTokenRoutes()
	s.registerMobileAuthRoutes()
	s.registerPortalRoutes()
	s.registerSystemRoutes()
	s.registerNotificationRoutes()
	s.registerJobRoutes()
	s.registerSearchRoutes()
	s.registerFileRoutes()
	s.registerAnydropRoutes()
	s.registerNoteRoutes()
	s.registerDockerRoutes()
	s.registerStorageRoutes()
	s.registerTerminalRoutes()
	s.registerOpsRoutes()
	s.registerAppSettingsRoutes()
	s.registerIconRoutes()
	s.registerMaintenanceRoutes()
	s.registerWeatherRoutes()
	s.registerAppStoreRoutes()
	s.registerAgentRoutes()

	// Streaming & real-time endpoints mounted directly on chi (zero memory bloat for GB uploads/video/zip!).
	r.Post("/api/v1/files/upload", s.handleStreamUpload)
	r.Get("/api/v1/files/raw", s.handleRawFileStream)
	r.Get("/api/v1/files/thumb", s.handleFileThumbnail)
	r.Post("/api/v1/files/batch/download", s.handleBatchZipDownload)
	r.Post("/api/v1/anydrop/upload", s.handleAnydropUpload)
	r.Post("/api/v1/notes/files", s.handleNoteUpload)
	r.Get("/api/v1/notes/files/{id}", s.handleNoteDownload)
	r.Get("/api/v1/notes/{id}/references/{index}", s.handleNoteReference)
	r.Head("/api/v1/notes/{id}/references/{index}", s.handleNoteReference)
	r.Get("/api/v1/anydrop/messages/{id}/raw", s.handleAnydropRaw)
	r.Head("/api/v1/anydrop/messages/{id}/raw", s.handleAnydropRaw)
	r.Post("/api/v1/portal/wallpaper", s.handleWallpaperUpload)
	r.Get("/api/v1/portal/wallpaper", s.handleWallpaperServe)
	r.Get("/api/v1/icons/dashboard/{name}", s.handleDashboardIconSVG)
	r.Get("/api/v1/appstore/assets/{sourceId}/{slug}/{filename}", s.handleAppStoreAsset)
	r.Post("/api/v1/appstore/local/{storeId}/apps/{slug}/icon", s.handleLocalAppIconUpload)
	r.Post("/api/v1/appstore/local/{storeId}/apps/{slug}/screenshots", s.handleLocalAppScreenshotUpload)
	r.Delete("/api/v1/appstore/local/{storeId}/apps/{slug}/screenshots/{filename}", s.handleLocalAppScreenshotDelete)
	r.Get("/api/v1/appstore/local/{storeId}/export", s.handleLocalStoreExport)
	r.Get("/api/v1/system/backup/export", s.handleBackupExport)
	r.Get("/api/v1/auth/webview-enter", s.handleWebViewEnter)
	r.Get("/api/v1/terminal/ws", s.handleTerminalWS)
	r.Get("/api/v1/agents/tasks/{id}/stream", s.handleAgentTaskStream)
	r.Post("/api/v1/agents/attachments", s.handleAgentAttachmentUpload)
	r.Get("/api/v1/agents/attachments/{id}/raw", s.handleAgentAttachmentRaw)
	r.Head("/api/v1/agents/attachments/{id}/raw", s.handleAgentAttachmentRaw)

	// Authenticated SSE stream endpoint outside Huma's JSON response lifecycle.
	r.Get("/api/v1/events", func(w http.ResponseWriter, req *http.Request) {
		if userFromContext(req.Context()) == nil {
			http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
			return
		}
		deps.EventHub.ServeHTTP(w, req)
	})

	// Mount embedded Vue 3 SPA fallback for all non-API routes.
	spaHandler, err := web.SPAHandler()
	if err != nil {
		return nil, err
	}
	r.NotFound(spaHandler.ServeHTTP)

	return s, nil
}

// StartBackgroundPublisher broadcasts live system metrics and watches features.json changes
// strictly while >= 1 SSE browser tab is connected (zero idle CPU overhead).
// The returned channel closes once the Agent manager has drained on shutdown.
func (s *Server) StartBackgroundPublisher(ctx context.Context) <-chan struct{} {
	s.jobs.Recover(ctx)
	if s.deps.AgentManager != nil {
		if _, err := s.deps.AgentManager.RecoverInterrupted(ctx); err != nil {
			log.Printf("recover interrupted Agent runs: %v", err)
		}
	}
	if s.deps.CronScheduler != nil {
		s.deps.CronScheduler.Start(ctx)
	}
	ticker := time.NewTicker(2 * time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer ticker.Stop()
		defer func() {
			if s.deps.AgentManager != nil {
				s.deps.AgentManager.Shutdown()
			}
		}()
		lastFeaturesHash := hashFileQuick(s.deps.Paths.FeaturesFile)
		lastAlertCheck := time.Time{}

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				currentHash := hashFileQuick(s.deps.Paths.FeaturesFile)
				if currentHash != lastFeaturesHash {
					lastFeaturesHash = currentHash
					if s.deps.EventHub.SubscriberCount() > 0 {
						features, distro, err := bootstrap.InspectAll(s.deps.Paths.FeaturesFile)
						if err == nil {
							s.deps.EventHub.Publish("feature.updated", map[string]any{
								"distro":   distro,
								"features": features,
							})
						}
					}
				}

				needAlertCheck := time.Since(lastAlertCheck) >= 30*time.Second
				if s.deps.EventHub.SubscriberCount() > 0 || needAlertCheck {
					snap := s.deps.Monitor.Collect(ctx)
					if s.deps.EventHub.SubscriberCount() > 0 {
						s.deps.EventHub.Publish("system.metrics", snap)
					}
					if needAlertCheck {
						lastAlertCheck = time.Now()
						if s.deps.Notifier != nil {
							s.deps.Notifier.EvaluateSnapshot(ctx, snap)
						}
					}
				}
			}
		}
	}()
	return done
}

func userFromContext(ctx context.Context) *store.User {
	u, _ := ctx.Value(userContextKey).(*store.User)
	return u
}

func tokenScopeFromContext(ctx context.Context) string {
	sc, _ := ctx.Value(tokenScopeContextKey).(string)
	return sc
}

func requireAuth(ctx context.Context) (*store.User, error) {
	u := userFromContext(ctx)
	if u == nil {
		return nil, huma.Error401Unauthorized("未登录或会话已过期，请重新登录")
	}
	return u, nil
}

func sessionContextMiddleware(st *store.Store, ma *mobileAuthState) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if st != nil {
				authed := false
				if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
					if u, err := st.ValidateSession(r.Context(), c.Value); err == nil && u != nil {
						ctx := context.WithValue(r.Context(), userContextKey, u)
						r = r.WithContext(ctx)
						authed = true
					}
				}
				if !authed {
					rawPAT := extractPATFromRequest(r)
					if rawPAT != "" {
						if u, scope, err := st.ValidateAPIToken(r.Context(), rawPAT); err == nil && u != nil {
							if !patScopeAllows(scope, r.Method, r.URL.Path) {
								http.Error(w, `{"title":"Forbidden","status":403,"detail":"当前个人访问令牌权限范围不允许访问该接口"}`, http.StatusForbidden)
								return
							}
							ctx := context.WithValue(r.Context(), userContextKey, u)
							ctx = context.WithValue(ctx, tokenScopeContextKey, scope)
							r = r.WithContext(ctx)
							authed = true
						}
					}
				}
				if !authed && ma != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) && isMediaTicketPath(r.URL.Path) {
					ticket := strings.TrimSpace(r.URL.Query().Get("ticket"))
					if ticket != "" {
						if u, scope, ok := ma.validateMediaTicket(ticket); ok && u != nil {
							if scope != "" && !patScopeAllows(scope, r.Method, r.URL.Path) {
								http.Error(w, `{"title":"Forbidden","status":403,"detail":"当前媒体票据权限范围不允许访问该资源"}`, http.StatusForbidden)
								return
							}
							ctx := context.WithValue(r.Context(), userContextKey, u)
							if scope != "" {
								ctx = context.WithValue(ctx, tokenScopeContextKey, scope)
							}
							r = r.WithContext(ctx)
						}
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func extractPATFromRequest(r *http.Request) string {
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			return strings.TrimSpace(auth[7:])
		}
	}
	if key := strings.TrimSpace(r.Header.Get("X-API-Key")); key != "" {
		return key
	}
	return ""
}

func patScopeAllows(scope, method, path string) bool {
	switch scope {
	case "full":
		return true
	case "readonly":
		return method == http.MethodGet || method == http.MethodHead
	case "anydrop":
		return strings.HasPrefix(path, "/api/v1/anydrop") || path == "/api/v1/auth/status"
	default:
		return false
	}
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// csrfProtectionMiddleware enforces Same-Origin checks on state-changing requests
// carrying a session cookie (defense-in-depth alongside SameSite=Lax cookies).
func csrfProtectionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if _, err := r.Cookie(sessionCookieName); err == nil {
				if sfs := r.Header.Get("Sec-Fetch-Site"); sfs == "cross-site" {
					http.Error(w, "cross-site request blocked", http.StatusForbidden)
					return
				}
				if origin := r.Header.Get("Origin"); origin != "" {
					u, err := url.Parse(origin)
					if err != nil || !strings.EqualFold(u.Host, r.Host) {
						http.Error(w, "origin mismatch", http.StatusForbidden)
						return
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// loginRateLimitMiddleware locks an IP out of auth login/exchange endpoints after repeated failures.
func loginRateLimitMiddleware(l *ratelimit.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || (r.URL.Path != "/api/v1/auth/login" && r.URL.Path != "/api/v1/auth/device-login" && r.URL.Path != "/api/v1/auth/pair-exchange") {
				next.ServeHTTP(w, r)
				return
			}
			ip := ratelimit.ClientIP(r)
			if locked, retry := l.Check(ip); locked {
				w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"title":"Too Many Requests","status":429,"detail":"登录失败次数过多，请稍后再试"}`))
				return
			}
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			switch rec.status {
			case http.StatusUnauthorized:
				l.Fail(ip)
			case http.StatusOK:
				l.Reset(ip)
			}
		})
	}
}

// serveUserFile sets safe headers for user-controlled content: only a whitelist of passive
// media types may render inline; everything else (html, svg, xml, js...) is forced to download.
func serveUserFile(w http.ResponseWriter, r *http.Request, displayName string, forceDownload bool, f *os.File, modTime time.Time) {
	inline := !forceDownload && isInlineSafe(displayName, f)
	if !inline {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": displayName}))
	}
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src 'self'; media-src 'self'; style-src 'unsafe-inline'")
	http.ServeContent(w, r, displayName, modTime, f)
}

func isInlineSafe(name string, f *os.File) bool {
	ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	if ct == "" {
		buf := make([]byte, 512)
		n, _ := f.ReadAt(buf, 0)
		ct = http.DetectContentType(buf[:n])
	}
	ct = strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	if ct == "image/svg+xml" {
		return false
	}
	switch {
	case strings.HasPrefix(ct, "image/"), strings.HasPrefix(ct, "video/"), strings.HasPrefix(ct, "audio/"), ct == "text/plain":
		return true
	}
	return false
}

func hashFileQuick(path string) string {
	if path == "" {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}
