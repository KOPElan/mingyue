package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"os"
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
	"github.com/KOPElan/mingyue/internal/service/anydrop"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/store"
	"github.com/KOPElan/mingyue/web"
)

const sessionCookieName = "mingyue_session"

type ctxKey int

const userContextKey ctxKey = 1

// Dependencies bundles all runtime services required by the HTTP server.
type Dependencies struct {
	Paths          config.Paths
	Store          *store.Store
	Monitor        *platform.Monitor
	HelperClient   *helper.Client
	AuditLogger    audit.Logger
	EventHub       *events.Hub
	FileManager    *files.Manager
	AnydropService *anydrop.Service
}

// Server wraps the HTTP router, Huma OpenAPI instance, and background SSE poller.
type Server struct {
	Router  chi.Router
	HumaAPI huma.API
	deps    Dependencies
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

	r := chi.NewRouter()
	r.Use(securityHeadersMiddleware)
	r.Use(csrfProtectionMiddleware)
	r.Use(sessionContextMiddleware(deps.Store))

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
		Router:  r,
		HumaAPI: humaAPI,
		deps:    deps,
	}

	s.registerHealthRoutes()
	s.registerAuthRoutes()
	s.registerPortalRoutes()
	s.registerSystemRoutes()
	s.registerFileRoutes()
	s.registerAnydropRoutes()
	s.registerDockerRoutes()

	// Streaming & real-time endpoints mounted directly on chi (zero memory bloat for GB uploads/video/zip!).
	r.Post("/api/v1/files/upload", s.handleStreamUpload)
	r.Get("/api/v1/files/raw", s.handleRawFileStream)
	r.Post("/api/v1/files/batch/download", s.handleBatchZipDownload)
	r.Post("/api/v1/anydrop/upload", s.handleAnydropUpload)
	r.Get("/api/v1/anydrop/messages/{id}/raw", s.handleAnydropRaw)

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
func (s *Server) StartBackgroundPublisher(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	go func() {
		defer ticker.Stop()
		lastFeaturesHash := hashFileQuick(s.deps.Paths.FeaturesFile)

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

				if s.deps.EventHub.SubscriberCount() > 0 {
					snap := s.deps.Monitor.Collect(ctx)
					s.deps.EventHub.Publish("system.metrics", snap)
				}
			}
		}
	}()
}

func userFromContext(ctx context.Context) *store.User {
	u, _ := ctx.Value(userContextKey).(*store.User)
	return u
}

func requireAuth(ctx context.Context) (*store.User, error) {
	u := userFromContext(ctx)
	if u == nil {
		return nil, huma.Error401Unauthorized("未登录或会话已过期，请重新登录")
	}
	return u, nil
}

func sessionContextMiddleware(st *store.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if st != nil {
				if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
					if u, err := st.ValidateSession(r.Context(), c.Value); err == nil && u != nil {
						ctx := context.WithValue(r.Context(), userContextKey, u)
						r = r.WithContext(ctx)
					}
				}
			}
			next.ServeHTTP(w, r)
		})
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
